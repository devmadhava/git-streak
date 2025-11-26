package commands

import (
	"fmt"
	"git-streak/src/util"
	"strings"
)

var routerWithoutRepo = map[util.Mode]func(){
	util.MODE_LOCAL:  runAccountLocal,
	util.MODE_ONLINE: runAccountOnline,
}

var routerWithRepo = map[util.Mode]func(string){
	util.MODE_LOCAL:  runRepoLocal,
	util.MODE_ONLINE: runRepoOnline,
}

func RunShow(online bool, repo string) {
	repoName := strings.TrimSpace(repo)
	// Mode of Fetch
	mode := util.MODE_LOCAL
	if online {
		mode = util.MODE_ONLINE
	}

	if repoName == "" {
		routerWithoutRepo[mode]()
	} else {
		routerWithRepo[mode](repoName)
	}

}

func runAccountLocal() {
	fmt.Println("Running account-local mode…")
}

func runAccountOnline() {
	fmt.Println("Running account-online mode…")
}

func runRepoLocal(repoName string) {
	fmt.Printf("Running repo-local mode on %s…\n", repoName)
}

func runRepoOnline(repoName string) {
	fmt.Printf("Running repo-online mode on %s…\n", repoName)
}
