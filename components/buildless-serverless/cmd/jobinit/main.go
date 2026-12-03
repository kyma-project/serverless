package main

import (
	"fmt"
	"log"
	"os"
	"regexp"

	"github.com/go-git/go-git/v5/plumbing/protocol/packp/capability"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
	serverlessv1alpha2 "github.com/kyma-project/serverless/components/buildless-serverless/api/v1alpha2"
	"github.com/kyma-project/serverless/components/common/fips"
	"github.com/vrischmann/envconfig"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	gogitssh "github.com/go-git/go-git/v5/plumbing/transport/ssh"
	"github.com/pkg/errors"
	crypto_ssh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

const envPrefix = "APP"

var commitSHARegexp = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)

type initConfig struct {
	RepositoryURL         string
	RepositoryReference   string
	RepositoryCommit      string
	DestinationPath       string
	RepositoryAuthType    serverlessv1alpha2.RepositoryAuthType `envconfig:"optional"`
	RepositoryUsername    string                                `envconfig:"optional"`
	RepositoryPassword    string                                `envconfig:"optional"`
	RepositoryKey         string                                `envconfig:"optional"`
	RepositoryKnownHosts  string                                `envconfig:"optional"`
	IsKymaFipsModeEnabled bool                                  `envconfig:"default=false"`
}

func main() {
	log.Println("Start repo fetcher...")

	cfg := initConfig{}
	if err := envconfig.InitWithPrefix(&cfg, envPrefix); err != nil {
		log.Fatalf("while reading env variables: %s", err.Error())
	}

	if cfg.IsKymaFipsModeEnabled && !fips.IsFIPS140Only() {
		fmt.Printf("FIPS 140 exclusive mode is not enabled. Check GODEBUG flags. FIPS not enforced\n")
		panic("FIPS 140 exclusive mode is not enabled. Check GODEBUG flags.")
	}

	auth, err := chooseAuth(cfg)
	failOnErr(err, "unable to choose auth")

	// required by Azure Devops (works with Github, Gitlab, Bitbucket)
	// https://github.com/go-git/go-git/blob/master/_examples/azure_devops/main.go#L21-L36
	transport.UnsupportedCapabilities = []capability.Capability{
		capability.ThinPack,
	}

	log.Printf("Clone repo from url: %s and commit: %s...\n", cfg.RepositoryURL, cfg.RepositoryCommit)
	err = clone(cfg, auth)
	failOnErr(err, "while cloning repository from commit")

	log.Printf("Cloned repository: %s, from commit: %s, to path: %s", cfg.RepositoryURL, cfg.RepositoryCommit, cfg.DestinationPath)
}

func clone(c initConfig, auth transport.AuthMethod) error {
	cloneOpts := &git.CloneOptions{
		URL:  c.RepositoryURL,
		Auth: auth,
	}

	// For a commit SHA the controller already resolved the exact hash; clone the
	// default branch and let the checkout below land on it.  For a named reference
	// (branch or tag) use SingleBranch for efficiency: try refs/heads/ first,
	// fall back to refs/tags/ if the branch clone fails.
	if !commitSHARegexp.MatchString(c.RepositoryReference) {
		cloneOpts.ReferenceName = plumbing.NewBranchReferenceName(c.RepositoryReference)
		cloneOpts.SingleBranch = true
	}

	r, err := git.PlainClone(c.DestinationPath, false, cloneOpts)
	if err != nil && !commitSHARegexp.MatchString(c.RepositoryReference) {
		// Branch ref not found — retry as a tag.
		cloneOpts.ReferenceName = plumbing.NewTagReferenceName(c.RepositoryReference)
		if err2 := os.RemoveAll(c.DestinationPath); err2 != nil {
			return errors.Wrap(err2, "while cleaning destination path before tag retry")
		}
		r, err = git.PlainClone(c.DestinationPath, false, cloneOpts)
	}
	if err != nil {
		return err
	}

	wt, err := r.Worktree()
	if err != nil {
		return err
	}

	err = wt.Checkout(&git.CheckoutOptions{
		Hash: plumbing.NewHash(c.RepositoryCommit),
	})
	if err != nil {
		return err
	}

	return nil
}

func failOnErr(err error, msg string) {
	if err != nil {
		if msg != "" {
			err = errors.Wrap(err, msg)
		}
		fmt.Println(err.Error())
		os.Exit(1)
	}
}

func chooseAuth(cfg initConfig) (transport.AuthMethod, error) {
	if cfg.RepositoryAuthType == "" {
		log.Printf("Repository auth type not provided, skipping authorization")
		return nil, nil
	}
	switch cfg.RepositoryAuthType {
	case serverlessv1alpha2.RepositoryAuthSSHKey:
		return sshAuth([]byte(cfg.RepositoryKey), cfg.RepositoryPassword, cfg.RepositoryKnownHosts)
	case serverlessv1alpha2.RepositoryAuthBasic:
		return basicAuth(cfg.RepositoryUsername, cfg.RepositoryPassword)
	default:
		return nil, fmt.Errorf("unknown repository auth type: %s", cfg.RepositoryAuthType)
	}
}

func sshAuth(sshPrivateKey []byte, sshPassword string, knownHostsData string) (transport.AuthMethod, error) {
	auth, err := gogitssh.NewPublicKeys("git", sshPrivateKey, sshPassword)
	if err != nil {
		return nil, errors.Wrap(err, "unable to parse private key")
	}

	if knownHostsData == "" {
		return nil, errors.New("known_hosts not provided")
	}
	hostKeyCallback, err := writeKnownHostsAndBuildCallback([]byte(knownHostsData))
	if err != nil {
		return nil, errors.Wrap(err, "unable to parse known_hosts")
	}
	auth.HostKeyCallback = hostKeyCallback

	return auth, nil
}

func writeKnownHostsAndBuildCallback(data []byte) (crypto_ssh.HostKeyCallback, error) {
	f, err := os.CreateTemp("", "known_hosts_*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	return knownhosts.New(f.Name())
}

func basicAuth(username, password string) (transport.AuthMethod, error) {
	return &http.BasicAuth{
		Username: username,
		Password: password,
	}, nil
}
