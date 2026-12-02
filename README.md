You will need Go, Postgres, and Goose installed to run the program.
Run these commands from the directory root unless cd is specified.
Instructions were written for Macs, other system commands may vary.

INSTALL THE GATOR CLI

go build gator
go install . 

SET UP THE CONFIG FILE

touch ~/.gatorconfig.json
echo '{"db_url": "connection_string_goes_here", "current_user_name": "username_goes_here"}' > ~/.gatorconfig.json

SET UP THE DATABASE SCHEMA

psql
CREATE DATABASE gator;
exit

cd sql/schema
goose postgres 'postgres://username:@localhost:5432/gator' up // replace username with your system username

RUN THE GATOR COMMANDS // first make sure PostgreSQL is running

gator register username // sets current_user_name in ~/.gatorconfig.json to the input username
gator login username // sets current_user_name in ~/.gatorconfig.json to a registered username
gator reset
gator listusers
gator addfeed name url // current user automatically follows feed
gator listfeeds
gator follow url
gator unfollow url
gator agg durationstring // run before browse to create posts, exit agg with keys Control + C
gator browse limit // limit is optional and defaults to 2 posts