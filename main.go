package main

import (
	"flag"
	"fmt"
	"git-streak/src/commands"
	"os"
)

func main() {
	// Show Flag shows the current streak - Main level command / root level command
	showCmd := flag.NewFlagSet("show", flag.ExitOnError)

	// Show Commands -o flag and -r flag where -o shows online commits and -r <Repo name> shows Repo specific commits
	// o or online flag that indicates whether to fetch online repo commits or local level commits
	onlineFlagDesc := "Use Commits that are Pushed Online"
	online := showCmd.Bool("o", false, onlineFlagDesc)
	showCmd.BoolVar(online, "online", false, onlineFlagDesc)

	// r or repo flag that indicates whether to fetch repository commits or fall back to user
	repoFlagDesc := "Target specific Repository"
	repo := showCmd.String("r", "", repoFlagDesc)
	showCmd.StringVar(repo, "repo", "", repoFlagDesc)

	if len(os.Args) < 2 {
		printTUI()
		return
	}

	// The second Argument after git-streak
	switch os.Args[1] {
	case "show":
		_ = showCmd.Parse(os.Args[2:])
		// online and repo are already pointers so we use * to send value
		commands.RunShow(*online, *repo)
	default:
		fmt.Println("Unknown Command: " + os.Args[1])
		printHelp()
	}

}

func printTUI() {
	fmt.Println("TUI Mode has not bee made yet! :(")
}

func printHelp() {
	fmt.Println("Command List")
	fmt.Println("	git-streak show [options]")
	fmt.Println("		Options:")
	fmt.Println("		-o, --online          Use online mode (GitHub API)")
	fmt.Println("  		-r, --repo <repo>     Target repo (local path or GitHub repo)")
}
