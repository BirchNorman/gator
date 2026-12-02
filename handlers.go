package main

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/BirchNorman/gator/internal/database"
	"github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		log.Fatal("a username is required")
	}

	dbUser, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		if strings.Contains(err.Error(), "no rows in result set") {
			err = fmt.Errorf("user not logged in")
		}
		return err
	}

	err = s.ptrCfg.SetUser(dbUser.Name)
	if err != nil {
		return err
	}

	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		log.Fatal("a username is required")
	}
	db := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
	}

	dbUser, err := s.db.CreateUser(context.Background(), db)
	if err != nil {
		return err
	}
	err = s.ptrCfg.SetUser(dbUser.Name)
	fmt.Println(cmd.args[0])

	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		log.Fatal("Unsucessfully deleted users")
	}
	fmt.Print("Sucessfully deleted users")

	return nil
}

func handlerListUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, user := range users {
		if user == s.ptrCfg.CurrentUserName {
			fmt.Printf("\n* %v (current)", user)
		} else {
			fmt.Printf("\n* %v", user)
		}
	}

	return nil
}

func handlerAgg(s *state, cmd command) error {

	if len(cmd.args) != 1 {
		log.Fatal("a duration string is required")
	}
	time_between_reqs := cmd.args[0]

	timeBetweenRequests, err := time.ParseDuration(time_between_reqs)
	if err != nil {
		return err
	}

	ticker := time.NewTicker(timeBetweenRequests)
	fmt.Printf("\nCollecting feeds every %v\n", timeBetweenRequests)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		log.Fatal("a feed name and URL are required")
	}

	feedName := strings.Join(cmd.args[:len(cmd.args)-1], " ")
	feedUrl := cmd.args[len(cmd.args)-1]

	arg := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      feedName,
		Url:       feedUrl,
		UserID:    user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), arg)
	if err != nil {
		return err
	}

	fmt.Println(feed.ID)
	fmt.Println(feed.CreatedAt)
	fmt.Println(feed.UpdatedAt)
	fmt.Println(feed.Name)
	fmt.Println(feed.Url)
	fmt.Println(feed.UserID)

	feedFollowParams := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	_, err = s.db.CreateFeedFollow(context.Background(), feedFollowParams)
	if err != nil {
		return err
	}

	return nil
}

func handlerListFeeds(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		log.Fatal("no arguments are required")
	}

	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, feed := range feeds {

		user, err := s.db.GetUserById(context.Background(), feed.UserID)
		if err != nil {
			return err
		}

		fmt.Println(feed.Name)
		fmt.Println(feed.Url)
		fmt.Println(user.Name)

	}

	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		log.Fatal("a url is required")
	}

	feedUrl := cmd.args[0]

	feed, err := s.db.GetFeedFromURL(context.Background(), feedUrl)
	if err != nil {
		return err
	}

	feedFollowParams := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	_, err = s.db.CreateFeedFollow(context.Background(), feedFollowParams)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") == true {
			log.Fatalf("you are already following %s", feed.Name)
		} else {
			return err
		}
	}

	fmt.Println(user.Name)
	fmt.Println(feed.Name)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {

	feedFollowsForUserRows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	for _, row := range feedFollowsForUserRows {
		fmt.Println(row.FeedName)
	}

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {

	if len(cmd.args) != 1 {
		log.Fatal("a url is required")
	}

	url := cmd.args[0]

	feed, err := s.db.GetFeedFromURL(context.Background(), url)
	if err != nil {
		return err
	}

	feedFollowParams := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	err = s.db.DeleteFeedFollow(context.Background(), feedFollowParams)
	if err != nil {
		return err
	}

	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {

	limit := int32(2)

	if len(cmd.args) == 1 {
		lim, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			log.Fatal("limit must be an integer")
		}
		limit = int32(lim)
	}

	params := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	}

	posts, err := s.db.GetPostsForUser(context.Background(), params)
	if err != nil {
		return err
	}
	for _, post := range posts {
		fmt.Printf("%+v", post)
	}

	return nil
}
