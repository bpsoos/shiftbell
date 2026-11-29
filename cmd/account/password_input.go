package account

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/term"
)

func readAccountPassword() (string, error) {
	if password, set := os.LookupEnv("ACCOUNT_PASSWORD"); set {
		if password == "" {
			return "", errors.New("ACCOUNT_PASSWORD is set but empty")
		}
		return password, nil
	}

	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return "", errors.New(
			"set ACCOUNT_PASSWORD or run in a terminal to enter a password",
		)
	}
	state, err := term.GetState(fd)
	if err != nil {
		return "", fmt.Errorf("read terminal settings: %w", err)
	}
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt, syscall.SIGTERM)
	defer func() {
		signal.Stop(interrupts)
		close(interrupts)
	}()
	go func() {
		if _, interrupted := <-interrupts; interrupted {
			if err := term.Restore(fd, state); err != nil {
				fmt.Fprintln(os.Stderr, "restore terminal:", err)
			}
			fmt.Fprintln(os.Stderr, "\nPassword entry cancelled.")
			os.Exit(1)
		}
	}()

	password, err := promptPassword(fd, "Password: ")
	if err != nil {
		return "", err
	}
	confirmation, err := promptPassword(fd, "Confirm password: ")
	if err != nil {
		return "", err
	}
	if password != confirmation {
		return "", errors.New("passwords do not match")
	}
	return password, nil
}

func promptPassword(fd int, prompt string) (string, error) {
	fmt.Fprint(os.Stderr, prompt)
	password, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	return string(password), nil
}
