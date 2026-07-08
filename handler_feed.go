package main

import (
	"context"
	"fmt"
	"time"

	"github.com/AFEScalante/gator/internal/database"
	"github.com/google/uuid"
)

func handlerAddfeed(s *state, cmd command) error {
	if len(cmd.args) != 2 {
		return fmt.Errorf("usage: %s <feedname> <feedurl>", cmd.name)
	}
	feedname := cmd.args[0]
	feedurl := cmd.args[1]

	ctx := context.Background()
	user, err := s.db.GetUser(ctx, s.config.CurrentUserName)
	if err != nil {
		return err
	}

	args := database.CreateFeedParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: feedname,
		Url: feedurl,
		UserID: user.ID,
	}

	feedCreated, err := s.db.CreateFeed(ctx, args)
	if err != nil {
		return err
	}

	fmt.Printf("Feed registered successfully!\n")
	fmt.Println(feedCreated)

	return nil
}

func handlerFeeds(s *state, cmd command) error {
	ctx := context.Background()

	feeds, err := s.db.GetFeeds(ctx)
	if err != nil {
		return fmt.Errorf("couldn't get feeds: %w", err)
	}

	for _, feed := range feeds {
		fmt.Printf("Name: %s | Url: %s | Username: %s\n", feed.Name, feed.Url, feed.Username.String)
	}

	return nil
}