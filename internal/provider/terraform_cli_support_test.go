package provider_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/stretchr/testify/require"
)

var (
	errProviderSource              = errors.New("cannot locate provider source")
	terraformTestProviderDirectory func() (string, error)
)

func TestMain(m *testing.M) {
	// A later runtime can start after the first test's cleanup. Only the
	// provider executable belongs to the whole test process.
	var directory string

	terraformTestProviderDirectory = sync.OnceValues(func() (string, error) {
		_, filename, _, ok := runtime.Caller(0)
		if !ok {
			return "", errProviderSource
		}

		var err error

		directory, err = os.MkdirTemp("", "terraform-provider-contentful-")
		if err != nil {
			return "", fmt.Errorf("create provider directory: %w", err)
		}

		providerPath := filepath.Join(directory, "terraform-provider-contentful")
		if runtime.GOOS == "windows" {
			providerPath += ".exe"
		}

		build := exec.CommandContext(context.Background(), "go", "build", "-o", providerPath, ".")
		build.Dir = filepath.Join(filepath.Dir(filename), "..", "..")

		output, err := build.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("build provider: %w\n%s", err, output)
		}

		return directory, nil
	})

	m.Run()

	if directory != "" {
		err := os.RemoveAll(directory)
		if err != nil {
			panic(err)
		}
	}
}

type terraformTestRuntime struct {
	terraformPath    string
	workingDirectory string
	cliConfigPath    string
	providerURL      string
	logPath          string
}

func newTerraformTestRuntime(t *testing.T) *terraformTestRuntime {
	t.Helper()
	skipWhenNotMocked(t)

	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for Terraform acceptance tests")
	}

	terraformPath := os.Getenv("TF_ACC_TERRAFORM_PATH")
	if terraformPath == "" {
		var err error

		terraformPath, err = exec.LookPath("terraform")
		require.NoError(t, err, "Terraform CLI must be on PATH or set with TF_ACC_TERRAFORM_PATH")
	}

	providerDirectory, err := terraformTestProviderDirectory()
	require.NoError(t, err)

	workingDirectory := t.TempDir()
	cliConfigPath := filepath.Join(workingDirectory, "terraform.rc")
	require.NoError(t, os.WriteFile(cliConfigPath, fmt.Appendf(nil, `
provider_installation {
  dev_overrides {
    "registry.terraform.io/cysp/contentful" = %q
  }
  direct {}
}
`, providerDirectory), 0o600))

	return &terraformTestRuntime{
		terraformPath:    terraformPath,
		workingDirectory: workingDirectory,
		cliConfigPath:    cliConfigPath,
		providerURL:      "https://contentful.invalid",
	}
}

func (runtime *terraformTestRuntime) writeConfig(t *testing.T, resources string) {
	t.Helper()

	configuration := fmt.Sprintf(`
terraform {
  required_providers {
    contentful = {
      source = "cysp/contentful"
    }
  }
}

provider "contentful" {
  access_token = %q
  url          = %q
}
%s
`, cmt.ValidAccessToken, runtime.providerURL, resources)
	// #nosec G703 -- The sole constructor assigns t.TempDir() to workingDirectory; the filename is constant.
	require.NoError(t, os.WriteFile(filepath.Join(runtime.workingDirectory, "main.tf"), []byte(configuration), 0o600))
}

func (runtime *terraformTestRuntime) run(ctx context.Context, arguments ...string) (string, error) {
	//nolint:gosec // Test-only Terraform CLI path and arguments are fixed by the caller.
	command := exec.CommandContext(ctx, runtime.terraformPath, arguments...)
	command.Dir = runtime.workingDirectory

	command.Env = append(os.Environ(),
		"TF_CLI_CONFIG_FILE="+runtime.cliConfigPath,
		"TF_IN_AUTOMATION=1",
	)
	if runtime.logPath != "" {
		command.Env = append(command.Env,
			"TF_LOG_PROVIDER=INFO",
			"TF_LOG_PATH="+runtime.logPath,
		)
	}

	output, err := command.CombinedOutput()

	return string(output), err
}
