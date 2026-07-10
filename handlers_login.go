package main

import (
	"context"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("username required")
	}

	name := cmd.args[0]

	_, err := s.db.GetUser(context.Background(), name)
	if err != nil {
		return fmt.Errorf("user does not exist")
	}

	if err := s.cfg.SetUser(name); err != nil {
		return err
	}

	fmt.Println("logged in as:", name)
	return nil
}