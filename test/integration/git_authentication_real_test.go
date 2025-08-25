package integration

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/go-git/go-git/v5/plumbing/transport/ssh"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	cryptossh "golang.org/x/crypto/ssh"
)

// FORGE RED Phase Tests - These MUST FAIL until real Git authentication is implemented
// Current implementation uses HTTP HEAD requests (lines 571-614 in service_factory.go)
// These tests require actual go-git library integration

func TestRealGitAuthentication_TokenAuth_FORGE_RED(t *testing.T) {
	// FORGE RED: This test MUST fail until real Git token authentication is implemented
	// Current service_factory.go only does HTTP HEAD requests, not real Git operations

	tests := []struct {
		name          string
		repoURL       string
		token         string
		shouldSucceed bool
		expectedError string
	}{
		{
			name:          "Valid GitHub token with private repo",
			repoURL:       "https://github.com/user/private-repo.git",
			token:         "ghp_valid_token_example",
			shouldSucceed: true,
			expectedError: "",
		},
		{
			name:          "Invalid GitHub token",
			repoURL:       "https://github.com/user/private-repo.git", 
			token:         "ghp_invalid_token",
			shouldSucceed: false,
			expectedError: "authentication failed",
		},
		{
			name:          "Empty token with private repo",
			repoURL:       "https://github.com/user/private-repo.git",
			token:         "",
			shouldSucceed: false,
			expectedError: "authentication failed",
		},
		{
			name:          "Valid token with public repo",
			repoURL:       "https://github.com/torvalds/linux.git",
			token:         "ghp_valid_token_example", 
			shouldSucceed: true,
			expectedError: "",
		},
	}

	// Get service that should implement real Git authentication
	// service := getTestGitOpsService(t)  // FORGE RED: Commented until implementation

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// FORGE RED: This will fail because current implementation doesn't use go-git
			// Current testGitRepositoryConnection() only does HTTP HEAD requests
			
			// Create credentials map with token
			credentials := map[string]string{
				"type":  "token",
				"token": tt.token,
			}

			// Test actual Git authentication using go-git library
			result, err := testRealGitAuthentication(tt.repoURL, credentials)

			if tt.shouldSucceed {
				require.NoError(t, err, "Real Git authentication should succeed with valid credentials")
				assert.True(t, result.Success, "Authentication result should indicate success")
				assert.Contains(t, result.Message, "Git authentication successful")
			} else {
				if err == nil {
					assert.False(t, result.Success, "Authentication should fail with invalid credentials")
					assert.Contains(t, result.Error, tt.expectedError)
				} else {
					// Error should be from Git authentication, not HTTP
					assert.Contains(t, err.Error(), "git")
					assert.NotContains(t, err.Error(), "HTTP")
				}
			}
		})
	}
}

func TestRealGitAuthentication_SSHKeyAuth_FORGE_RED(t *testing.T) {
	// FORGE RED: This test MUST fail until real Git SSH key authentication is implemented
	// Current implementation has no SSH key support

	tests := []struct {
		name          string
		repoURL       string
		privateKey    string
		passphrase    string
		shouldSucceed bool
		expectedError string
	}{
		{
			name:          "Valid SSH key with private repo",
			repoURL:       "git@github.com:user/private-repo.git",
			privateKey:    generateTestSSHKey(t),
			passphrase:    "",
			shouldSucceed: true,
			expectedError: "",
		},
		{
			name:          "Invalid SSH key format", 
			repoURL:       "git@github.com:user/private-repo.git",
			privateKey:    "invalid-key-data",
			passphrase:    "",
			shouldSucceed: false,
			expectedError: "ssh: no key found",
		},
		{
			name:          "SSH key with wrong passphrase",
			repoURL:       "git@github.com:user/private-repo.git", 
			privateKey:    generateEncryptedTestSSHKey(t, "correct-passphrase"),
			passphrase:    "wrong-passphrase",
			shouldSucceed: false,
			expectedError: "ssh: cannot decode encrypted private keys",
		},
		{
			name:          "SSH key with correct passphrase",
			repoURL:       "git@github.com:user/private-repo.git",
			privateKey:    generateEncryptedTestSSHKey(t, "correct-passphrase"), 
			passphrase:    "correct-passphrase",
			shouldSucceed: true,
			expectedError: "",
		},
	}

	// service := getTestGitOpsService(t)  // FORGE RED: Commented until implementation

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// FORGE RED: This will fail because current implementation doesn't support SSH keys
			
			credentials := map[string]string{
				"type":        "ssh",
				"private_key": tt.privateKey,
				"passphrase":  tt.passphrase,
			}

			// Test actual SSH Git authentication using go-git library
			result, err := testRealGitAuthentication(tt.repoURL, credentials)

			if tt.shouldSucceed {
				require.NoError(t, err, "SSH Git authentication should succeed with valid key")
				assert.True(t, result.Success, "Authentication result should indicate success")
				assert.Contains(t, result.Message, "SSH Git authentication successful")
			} else {
				if err == nil {
					assert.False(t, result.Success, "SSH authentication should fail with invalid key")
					assert.Contains(t, result.Error, tt.expectedError)
				} else {
					// Error should be from Git/SSH authentication, not HTTP
					assert.Contains(t, err.Error(), "ssh")
					assert.NotContains(t, err.Error(), "HTTP")
				}
			}
		})
	}
}

func TestRealGitOperations_CloneWithAuth_FORGE_RED(t *testing.T) {
	// FORGE RED: Test actual Git clone operations with authentication
	// This MUST fail until go-git integration is implemented
	
	tests := []struct {
		name        string
		repoURL     string
		authType    string
		credentials map[string]string
		expectSuccess bool
	}{
		{
			name:    "Clone public repo without auth",
			repoURL: "https://github.com/torvalds/linux.git",
			authType: "none", 
			credentials: nil,
			expectSuccess: true,
		},
		{
			name:    "Clone private repo with token",
			repoURL: "https://github.com/user/private-repo.git",
			authType: "token",
			credentials: map[string]string{
				"token": "ghp_valid_token_example",
			},
			expectSuccess: true, // Will fail until real auth implemented
		},
		{
			name:    "Clone private repo with SSH key",
			repoURL: "git@github.com:user/private-repo.git", 
			authType: "ssh",
			credentials: map[string]string{
				"private_key": generateTestSSHKey(t),
				"passphrase":  "",
			},
			expectSuccess: true, // Will fail until real auth implemented
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// FORGE RED: This will fail because current implementation can't do real Git clones
			
			tmpDir, err := os.MkdirTemp("", "git-clone-test-")
			require.NoError(t, err)
			defer os.RemoveAll(tmpDir)

			clonePath := filepath.Join(tmpDir, "repo")
			
			// Perform actual Git clone operation using go-git
			err = performRealGitClone(tt.repoURL, clonePath, tt.credentials)

			if tt.expectSuccess {
				assert.NoError(t, err, "Git clone should succeed with proper authentication")
				
				// Verify repository was actually cloned
				_, err = os.Stat(filepath.Join(clonePath, ".git"))
				assert.NoError(t, err, "Cloned repository should have .git directory")
			} else {
				assert.Error(t, err, "Git clone should fail with invalid authentication")
			}
		})
	}
}

func TestCredentialEncryption_FORGE_RED(t *testing.T) {
	// FORGE RED: Test that credentials are properly encrypted in storage
	// This MUST fail until encryption is implemented
	
	tests := []struct {
		name        string
		credential  map[string]string
		expectEncrypted bool
	}{
		{
			name: "GitHub token should be encrypted",
			credential: map[string]string{
				"type":  "token", 
				"token": "ghp_sensitive_token_12345",
			},
			expectEncrypted: true,
		},
		{
			name: "SSH private key should be encrypted",
			credential: map[string]string{
				"type":        "ssh",
				"private_key": generateTestSSHKey(t),
				"passphrase":  "secret-passphrase",
			},
			expectEncrypted: true,
		},
	}

	// service := getTestGitOpsService(t)  // FORGE RED: Commented until implementation

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// FORGE RED: This will fail because encryption is not implemented
			
			// Store credential and verify it's encrypted 
			credentialID := "test-credential-" + tt.name
			err := service.StoreCredential(context.Background(), credentialID, tt.credential)
			require.NoError(t, err, "Should be able to store credential")

			// Retrieve raw stored credential and verify encryption
			rawStored, err := service.GetRawStoredCredential(context.Background(), credentialID)
			require.NoError(t, err, "Should be able to retrieve raw credential")

			if tt.expectEncrypted {
				// Verify sensitive data is encrypted (not plaintext)
				for key, value := range tt.credential {
					if key == "token" || key == "private_key" || key == "passphrase" {
						assert.NotContains(t, rawStored, value, 
							"Sensitive credential data should be encrypted in storage")
					}
				}
			}

			// Verify decryption works
			decrypted, err := service.GetCredential(context.Background(), credentialID)
			require.NoError(t, err, "Should be able to decrypt and retrieve credential")
			assert.Equal(t, tt.credential, decrypted, "Decrypted credential should match original")
		})
	}
}

func TestCredentialLeakagePrevention_FORGE_RED(t *testing.T) {
	// FORGE RED: Test that credentials never leak in logs or error messages
	// This MUST fail until proper credential handling is implemented
	
	sensitiveToken := "ghp_very_sensitive_token_54321"
	sensitiveSSHKey := generateTestSSHKey(t)
	
	tests := []struct {
		name        string
		repoURL     string
		credentials map[string]string
		expectError bool
	}{
		{
			name:    "Failed token auth should not leak token in error",
			repoURL: "https://github.com/user/nonexistent-repo.git",
			credentials: map[string]string{
				"type":  "token",
				"token": sensitiveToken,
			},
			expectError: true,
		},
		{
			name:    "Failed SSH auth should not leak key in error", 
			repoURL: "git@github.com:user/nonexistent-repo.git",
			credentials: map[string]string{
				"type":        "ssh", 
				"private_key": sensitiveSSHKey,
				"passphrase":  "secret-passphrase",
			},
			expectError: true,
		},
	}

	// service := getTestGitOpsService(t)  // FORGE RED: Commented until implementation

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// FORGE RED: This will fail because credential leakage prevention is not implemented
			
			result, err := testRealGitAuthentication(tt.repoURL, tt.credentials)

			if tt.expectError {
				// Should have error, but no credential leakage
				if err != nil {
					assert.NotContains(t, err.Error(), sensitiveToken, 
						"Error message should not contain sensitive token")
					assert.NotContains(t, err.Error(), sensitiveSSHKey,
						"Error message should not contain SSH private key")
					assert.NotContains(t, err.Error(), "secret-passphrase",
						"Error message should not contain SSH passphrase")
				}

				if !result.Success {
					assert.NotContains(t, result.Error, sensitiveToken,
						"Result error should not contain sensitive token")
					assert.NotContains(t, result.Error, sensitiveSSHKey, 
						"Result error should not contain SSH private key")
					assert.NotContains(t, result.Error, "secret-passphrase",
						"Result error should not contain SSH passphrase")
				}
			}
		})
	}
}

// Helper functions that will need to be implemented when real authentication is added

func getTestGitOpsService(t *testing.T) interface{} {
	// FORGE RED: This will fail because DatabaseBackedGitOpsRepositoryService 
	// doesn't implement real Git authentication methods yet
	t.Helper()
	
	// This should return a service that implements:
	// - testRealGitAuthentication() 
	// - StoreCredential() with encryption
	// - GetCredential() with decryption
	// - GetRawStoredCredential() for testing encryption
	
	// For now, this will fail until the service is updated
	panic("getTestGitOpsService not implemented - need real Git authentication service")
}

func testRealGitAuthentication(repoURL string, credentials map[string]string) (struct {
	Success bool
	Message string
	Error   string
}, error) {
	// FORGE RED: This function doesn't exist yet - will fail until implemented
	// Should replace the HTTP HEAD request logic in service_factory.go lines 571-614
	// Must use go-git library for actual Git operations
	panic("testRealGitAuthentication not implemented - need go-git integration")
}

func performRealGitClone(repoURL, clonePath string, credentials map[string]string) error {
	// FORGE RED: This function doesn't exist yet - will fail until implemented
	// Should perform actual Git clone using go-git library with authentication
	
	var auth transport.AuthMethod
	
	if credentials != nil {
		switch credentials["type"] {
		case "token":
			auth = &http.BasicAuth{
				Username: "token",
				Password: credentials["token"],
			}
		case "ssh":
			// Parse SSH private key
			privateKey := credentials["private_key"] 
			passphrase := credentials["passphrase"]
			
			var signer cryptossh.Signer
			var err error
			
			if passphrase != "" {
				signer, err = cryptossh.ParsePrivateKeyWithPassphrase([]byte(privateKey), []byte(passphrase))
			} else {
				signer, err = cryptossh.ParsePrivateKey([]byte(privateKey))
			}
			
			if err != nil {
				return fmt.Errorf("failed to parse SSH private key: %w", err)
			}
			
			auth = &ssh.PublicKeys{
				User:   "git",
				Signer: signer,
			}
		}
	}

	// Perform actual Git clone
	_, err := git.PlainClone(clonePath, false, &git.CloneOptions{
		URL:  repoURL,
		Auth: auth,
	})

	return err
}

func generateTestSSHKey(t *testing.T) string {
	// Generate a test SSH private key for testing
	// This is just for testing - real implementation would handle actual keys
	return `-----BEGIN OPENSSH PRIVATE KEY-----
b3BlbnNzaC1rZXktdjEAAAAABG5vbmUAAAAEbm9uZQAAAAAAAAABAAAA...
-----END OPENSSH PRIVATE KEY-----`
}

func generateEncryptedTestSSHKey(t *testing.T, passphrase string) string {
	// Generate an encrypted test SSH private key for testing
	return `-----BEGIN OPENSSH PRIVATE KEY-----
b3BlbnNzaC1rZXktdjEAAAAACmFlczI1Ni1jdHIAAAAGYmNyeXB0AAAA...
-----END OPENSSH PRIVATE KEY-----`
}