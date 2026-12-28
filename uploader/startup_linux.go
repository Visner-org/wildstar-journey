package main

import (
	"os"
	"path/filepath"
)

const unitName = "journey-uploader.service"

func unitPath() (string, error) {
	base, err := os.UserConfigDir()
	return filepath.Join(base, "systemd", "user", unitName), err
}

func startupOn(_ dir, exe string) error {
	path, err := unitPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := replaceFile(path, []byte(systemdUnit(exe)), 0o644); err != nil {
		return err
	}
	if err := command("systemctl", "--user", "daemon-reload"); err != nil {
		return err
	}
	return command("systemctl", "--user", "enable", "--now", unitName)
}

func startupOff(dir) error {
	path, err := unitPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}
	disableErr := command("systemctl", "--user", "disable", "--now", unitName)
	if err := os.Remove(path); err != nil {
		return err
	}
	if disableErr != nil {
		os.Remove(filepath.Join(filepath.Dir(path), "default.target.wants", unitName))
	}
	command("systemctl", "--user", "daemon-reload")
	return nil
}

func startupIsOn(dir) bool {
	path, err := unitPath()
	if err != nil {
		return false
	}
	_, err = os.Lstat(filepath.Join(filepath.Dir(path), "default.target.wants", unitName))
	return err == nil
}
