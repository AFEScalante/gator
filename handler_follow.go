package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/AFEScalante/gator/internal/database"
	"github.com/google/uuid"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %s <url>", cmd.name)
	}

	url := strings.TrimSpace(cmd.args[0])
	ctx := context.Background()
	feeds, err := s.db.GetFeedByUrl(ctx, url)
	if err != nil {
		return fmt.Errorf("couldn't find feed: %w", err)
	}
	if len(feeds) == 0 {
		return fmt.Errorf("no feed found with url: %s", url)
	}

	args := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feeds[0].ID,
	}

	createdFeed, err := s.db.CreateFeedFollow(ctx, args)
	if err != nil {
		return fmt.Errorf("couldn't follow feed: %w", err)
	}

	fmt.Printf("Feed followed successfully!\n")
	fmt.Println(createdFeed)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("usage: %s", cmd.name)
	}

	ctx := context.Background()
	feeds, err := s.db.GetFeedFollowsForUser(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("couldn't get feeds: %w", err)
	}

	for _, feed := range feeds {
		fmt.Printf("* %s\n", feed.FeedName)
	}

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %s <url>", cmd.name)
	}
	feedURL := cmd.args[0]

	ctx := context.Background()
	feeds, err := s.db.GetFeedByUrl(ctx, feedURL)
	if err != nil {
		return fmt.Errorf("couldn't find feed: %w", err)
	}
	if len(feeds) == 0 {
		return fmt.Errorf("no feed found with url: %s", feedURL)
	}

	arg := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feeds[0].ID,
	}

	err = s.db.DeleteFeedFollow(context.Background(), arg)
	if err != nil {
		return err
	}

	fmt.Println("Feed unfollowed successfully!")

	return nil
}
