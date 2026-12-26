package cmtesting

import "errors"

const defaultRateLimitPerSecond = 5

var errRateLimitPerSecondMustBePositive = errors.New("rate limit per second must be greater than zero")

type ServerOption func(*serverConfig) error

type serverConfig struct {
	omitEntryMutationResponseFields bool
	rateLimitPerSecond              int
}

func buildServerConfig(opts ...ServerOption) (serverConfig, error) {
	cfg := serverConfig{
		rateLimitPerSecond: defaultRateLimitPerSecond,
	}

	for _, opt := range opts {
		if opt == nil {
			continue
		}

		err := opt(&cfg)
		if err != nil {
			return serverConfig{}, err
		}
	}

	return cfg, nil
}

// WithOmittedEntryMutationResponseFields enables an adversarial response mode
// for provider tests. It is not part of the default CMA test-server contract.
func WithOmittedEntryMutationResponseFields() ServerOption {
	return func(cfg *serverConfig) error {
		cfg.omitEntryMutationResponseFields = true

		return nil
	}
}

func WithRateLimitPerSecond(limit int) ServerOption {
	return func(cfg *serverConfig) error {
		if limit <= 0 {
			return errRateLimitPerSecondMustBePositive
		}

		cfg.rateLimitPerSecond = limit

		return nil
	}
}
