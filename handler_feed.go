package main

import (
	"context"
	"fmt"
	"time"

	"github.com/AFEScalante/gator/internal/database"
	"github.com/google/uuid"
)

func handlerAddfeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		return fmt.Errorf("usage: %s <feedname> <feedurl>", cmd.name)
	}
	feedname := cmd.args[0]
	feedurl := cmd.args[1]

	ctx := context.Background()
	argsFeed := database.CreateFeedParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: feedname,
		Url: feedurl,
		UserID: user.ID,
	}

	feedCreated, err := s.db.CreateFeed(ctx, argsFeed)
	if err != nil {
		return err
	}

	argsFeedFollow := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feedCreated.ID,
	}

	_, err = s.db.CreateFeedFollow(ctx, argsFeedFollow)
	if err != nil {
		return fmt.Errorf("couldn't follow feed: %w", err)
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
		fmt.Printf("* Name: %s | Url: %s | Username: %s\n", feed.Feedname, feed.Url, feed.Username.String)
	}

	return nil
}