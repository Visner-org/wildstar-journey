package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func agentPath() (string, error) {
	home, err := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", agentLabel+".plist"), err
}

func startupOn(_ dir, exe string) error {
	path, err := agentPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := replaceFile(path, []byte(launchAgent(exe)), 0o644); err != nil {
		return err
	}
	user := fmt.Sprintf("gui/%d", os.Getuid())
	command("launchctl", "bootout", user+"/"+agentLabel) // an older one, if any
	command("launchctl", "enable", user+"/"+agentLabel)
	// The old one can take a moment to go.
	waitFor(5*time.Second, func() bool {
		err = command("launchctl", "bootstrap", user, path)
		return err == nil
	})
	return err
}

func startupOff(dir) error {
	path, err := agentPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}
	command("launchctl", "bootout", fmt.Sprintf("gui/%d/%s", os.Getuid(), agentLabel))
	return os.Remove(path)
}

func startupIsOn(dir) bool {
	path, err := agentPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}
