package main

import (
	"context"
	"fmt"
	"strconv"
	"gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := int32(2)

	if len(cmd.args) > 0 {
		n, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			return err
		}
		limit = int32(n)
	}

	posts, err := s.db.GetPostsForUser(
		context.Background(),
		database.GetPostsForUserParams{
			UserID: user.ID,
			Limit:  limit,
		},
	)
	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Println("----------------------------------------")
		fmt.Println("Title:", post.Title)
		fmt.Println("URL:", post.Url)

		if post.Description.Valid {
			fmt.Println("Description:", post.Description.String)
		}

		if post.PublishedAt.Valid {
			fmt.Println("Published:", post.PublishedAt.Time)
		}

		fmt.Println()
	}

	return nil
}