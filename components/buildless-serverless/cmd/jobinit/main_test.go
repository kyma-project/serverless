package main

import (
	"testing"

	serverlessv1alpha2 "github.com/kyma-project/serverless/components/buildless-serverless/api/v1alpha2"
	"github.com/kyma-project/serverless/components/common/gitauth"
	"github.com/stretchr/testify/require"
)

// testSSHPrivateKey is a test-only ed25519 private key (never used in production).
const testSSHPrivateKey = `-----BEGIN OPENSSH PRIVATE KEY-----
b3BlbnNzaC1rZXktdjEAAAAABG5vbmUAAAAEbm9uZQAAAAAAAAABAAAAMwAAAAtzc2gtZW
QyNTUxOQAAACBxHnGIyDaDlHM0PAtIAl3w+4Ww9yZbc0jKC+POd2TWTgAAAJjrWqly61qp
cgAAAAtzc2gtZWQyNTUxOQAAACBxHnGIyDaDlHM0PAtIAl3w+4Ww9yZbc0jKC+POd2TWTg
AAAEA0l/cWFLwTLu+xM9QkFtEvZxnd5bIKDBvr4JqXl6oG0HEecYjINoOUczQ8C0gCXfD7
hbD3JltzSMoL4853ZNZOAAAAEkk1NjcwODVAVDZWR1gzNzdNSgECAw==
-----END OPENSSH PRIVATE KEY-----`

// testKnownHosts is a known_hosts entry matching testSSHPrivateKey's public key, for host "github.com".
const testKnownHosts = "github.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHEecYjINoOUczQ8C0gCXfD7hbD3JltzSMoL4853ZNZO"

func TestSshAuth_MissingKnownHosts_UsesBuiltin(t *testing.T) {
	auth, err := sshAuth([]byte(testSSHPrivateKey), "", "")
	require.NoError(t, err)
	require.NotNil(t, auth)
}

func TestSshAuth_ValidKeyAndKnownHosts_ReturnsAuth(t *testing.T) {
	auth, err := sshAuth([]byte(testSSHPrivateKey), "", testKnownHosts)
	require.NoError(t, err)
	require.NotNil(t, auth)
	require.Equal(t, "user: git, name: ssh-public-keys", auth.String())
}

func TestSshAuth_InvalidKnownHostsFormat_ReturnsError(t *testing.T) {
	_, err := sshAuth([]byte(testSSHPrivateKey), "", "not a valid known_hosts entry!!!")
	require.ErrorContains(t, err, "unable to parse known_hosts")
}

func TestSshAuth_InvalidKey_ReturnsError(t *testing.T) {
	_, err := sshAuth([]byte("not-a-key"), "", testKnownHosts)
	require.ErrorContains(t, err, "unable to parse private key")
}

func TestChooseAuth_NoAuthType_ReturnsNil(t *testing.T) {
	cfg := initConfig{RepositoryAuthType: ""}
	auth, err := chooseAuth(cfg)
	require.NoError(t, err)
	require.Nil(t, auth)
}

func TestChooseAuth_SSHAuth_MissingKnownHosts_UsesBuiltin(t *testing.T) {
	cfg := initConfig{
		RepositoryAuthType:   serverlessv1alpha2.RepositoryAuthSSHKey,
		RepositoryKey:        testSSHPrivateKey,
		RepositoryKnownHosts: "",
	}
	auth, err := chooseAuth(cfg)
	require.NoError(t, err)
	require.NotNil(t, auth)
}

func TestChooseAuth_SSHAuth_ValidKeyAndKnownHosts_ReturnsAuth(t *testing.T) {
	cfg := initConfig{
		RepositoryAuthType:   serverlessv1alpha2.RepositoryAuthSSHKey,
		RepositoryKey:        testSSHPrivateKey,
		RepositoryKnownHosts: testKnownHosts,
	}
	auth, err := chooseAuth(cfg)
	require.NoError(t, err)
	require.NotNil(t, auth)
}

func TestBuiltinKnownHosts_IsValid(t *testing.T) {
	_, err := gitauth.WriteKnownHostsAndBuildCallback([]byte(gitauth.BuiltinKnownHosts))
	require.NoError(t, err)
}
