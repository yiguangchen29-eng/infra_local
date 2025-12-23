package vm

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/e2b-dev/infra/packages/shared/pkg/logger"
)

// SelectProvider selects and validates the VM provider based on configuration and platform
func SelectProvider(ctx context.Context, configuredProvider string) (ProviderType, error) {
	var provider ProviderType

	switch configuredProvider {
	case "qemu":
		provider = ProviderQEMU
	case "firecracker", "":
		provider = ProviderFirecracker
	default:
		logger.L().Warn(ctx, "Unknown VM provider, defaulting to firecracker",
			zap.String("configured", configuredProvider))
		provider = ProviderFirecracker
	}

	// Validate the provider is available on this platform
	if err := ValidateProvider(provider); err != nil {
		// Try to fall back to an alternative
		info := GetPlatformInfo()

		if provider == ProviderFirecracker && info.QEMUAvailable {
			logger.L().Warn(ctx, "Firecracker not available, falling back to QEMU",
				zap.String("os", info.OS))
			return ProviderQEMU, nil
		}

		return "", err
	}

	logger.L().Info(ctx, "Selected VM provider",
		zap.String("provider", string(provider)),
		zap.String("platform", fmt.Sprintf("%s/%s", GetPlatformInfo().OS, GetPlatformInfo().Arch)))

	return provider, nil
}

// MustSelectProvider selects a provider or panics
func MustSelectProvider(configuredProvider string) ProviderType {
	ctx := context.Background()
	provider, err := SelectProvider(ctx, configuredProvider)
	if err != nil {
		panic(fmt.Sprintf("Failed to select VM provider: %v", err))
	}
	return provider
}
