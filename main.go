package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"database/sql"

	"github.com/BirchNorman/gator/internal/config"
	"github.com/BirchNorman/gator/internal/database"
	_ "github.com/lib/pq"

	"github.com/google/uuid"
)

type state struct {
	ptrCfg *config.Config
	db     *database.Queries
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	db, err := sql.Open("postgres", cfg.DbURL)

	s := &state{
		ptrCfg: &cfg,
		db:     database.New(db),
	}

	cmds := &commands{
		registeredCommands: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("listusers", handlerListUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("listfeeds", handlerListFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	userInput := os.Args
	if len(userInput) < 2 {
		log.Fatal("not enough arguments were provided")
	}

	cmd := command{
		name: userInput[1],
		args: userInput[2:],
	}

	err = cmds.run(s, cmd)
	if err != nil {
		log.Fatal(err)
	}

}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.ptrCfg.CurrentUserName)
		if err != nil {
			return err
		}
		err = handler(s, cmd, user)
		return err
	}
}

func scrapeFeeds(s *state) error {
	nextFeed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}
	err = s.db.MarkFeedFetched(context.Background(), nextFeed.ID)
	if err != nil {
		return err
	}

	RSSFeed, err := fetchFeed(context.Background(), nextFeed.Url)
	if err != nil {
		return err
	}

	for _, item := range RSSFeed.Channel.Items {

		publishedAt := sql.NullTime{}

		const (
			Layout      = "01/02 03:04:05PM '06 -0700" // The reference time, in numerical order.
			ANSIC       = "Mon Jan _2 15:04:05 2006"
			UnixDate    = "Mon Jan _2 15:04:05 MST 2006"
			RubyDate    = "Mon Jan 02 15:04:05 -0700 2006"
			RFC822      = "02 Jan 06 15:04 MST"
			RFC822Z     = "02 Jan 06 15:04 -0700" // RFC822 with numeric zone
			RFC850      = "Monday, 02-Jan-06 15:04:05 MST"
			RFC1123     = "Mon, 02 Jan 2006 15:04:05 MST"
			RFC1123Z    = "Mon, 02 Jan 2006 15:04:05 -0700" // RFC1123 with numeric zone
			RFC3339     = "2006-01-02T15:04:05Z07:00"
			RFC3339Nano = "2006-01-02T15:04:05.999999999Z07:00"
			Kitchen     = "3:04PM"
		)
		layouts := []string{Layout, ANSIC, UnixDate, RubyDate, RFC822, RFC822Z, RFC850, RFC1123Z, RFC3339, RFC3339Nano, Kitchen}

		for _, layout := range layouts {
			if t, err := time.Parse(layout, item.PubDate); err == nil {
				publishedAt = sql.NullTime{
					Time:  t,
					Valid: true,
				}
			}
			if err != nil {
				return err
			}

		}

		postParams := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: item.Description,
			PublishedAt: publishedAt,
			FeedID:      nextFeed.ID,
		}

		type MyIsError struct {
			err string
		}

		err = s.db.CreatePost(context.Background(), postParams)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				continue
			} else {
				log.Printf("%v", err)
			}
		}
		log.Print("post created")

	}

	return nil
}
