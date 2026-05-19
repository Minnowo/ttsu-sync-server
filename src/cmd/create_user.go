package cmd

import (
	"context"
	"fmt"

	"ttsu-server/src/database"

	"github.com/urfave/cli/v3"
	"golang.org/x/crypto/bcrypt"
)

func CreateUser(ctx context.Context, cmd *cli.Command) error {

	username := cmd.String("username")
	password := cmd.String("password")

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("could not hash password: %w", err)
	}

	db, err := openDB(ctx)
	if err != nil {
		return fmt.Errorf("could not open database: %w", err)
	}
	defer db.Close()

	user := &database.UserTable{Name: username, Password: hash}

	if err := db.AddUser(ctx, db.Sqlx(), user); err != nil {
		return fmt.Errorf("could not create user: %w", err)
	}

	fmt.Printf("created user %q (id %d)\n", username, user.ID)

	return nil
}
