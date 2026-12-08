package cmd

import (
	"context"
	"errors"
	"fmt"
	"go/version"

	"github.com/kakeetopius/gover/releases"
	"github.com/kakeetopius/gover/util"
	"github.com/spf13/cobra"
)

func CheckCommand() *cobra.Command {
	checkCommand := &cobra.Command{
		Use:          "check",
		Short:        "Check for go versions higher than the current",
		SilenceUsage: true,
		RunE:         runCheck,
	}

	return checkCommand
}

func runCheck(cmd *cobra.Command, args []string) error {
	fmt.Println("Getting go versions...")
	allReleases, err := releases.Get(context.Background(), true)
	if err != nil {
		return err
	}

	currentVersion, err := util.GetCurrentGoVersion()
	if err != nil && !errors.Is(err, util.ErrCouldNotGetVersion) && !errors.Is(err, util.ErrGoNotInstalled) {
		return err
	}

	versionsHigherThanCurrent := make([]releases.GoRelease, 0)
	for _, release := range allReleases {
		if currentVersion != "" && version.Compare(currentVersion, release.Version) >= 0 {
			continue
		}
		versionsHigherThanCurrent = append(versionsHigherThanCurrent, release)
	}

	if len(versionsHigherThanCurrent) == 0 {
		fmt.Printf("Already at the latest go version: '%s'\n", currentVersion)
		return nil
	}

	if currentVersion == "" {
		fmt.Println("No go installation found")
		fmt.Println("Possible go versions to install: ")
	} else {
		fmt.Printf("\nCurrent go version is %s\n", currentVersion)
		fmt.Println("Go versions higher than the current: ")
	}

	for _, goVersion := range versionsHigherThanCurrent {
		ver := goVersion.Version
		if !goVersion.Stable {
			ver = fmt.Sprintf("%s (unstable)", goVersion.Version)
		}
		if installed, err := util.CheckIfGoVersionIsInstalled(ver); err == nil && installed {
			ver = fmt.Sprintf("%s -> available offline", goVersion.Version)
		}
		fmt.Println(ver)
	}

	return nil
}
