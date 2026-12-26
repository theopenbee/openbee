package env

import (
	"crypto/cipher"
	"fmt"
	"sort"

	"github.com/theopenbee/openbee/internal/apperr"
	"github.com/theopenbee/openbee/internal/infra/crypto"
	"github.com/theopenbee/openbee/internal/infra/model"
	"github.com/theopenbee/openbee/internal/infra/store"
)

// reservedKey is the env var name that openbee manages internally and must
// never be overridden by user-supplied env configs.
const reservedKey = "OPENBEE_API_KEY"

type Service struct {
	store *store.EnvConfigStore
	gcm   cipher.AEAD
}

func NewService(envStore *store.EnvConfigStore, encKey string) (*Service, error) {
	gcm, err := crypto.NewGCM(encKey)
	if err != nil {
		return nil, fmt.Errorf("init env service: %w", err)
	}
	return &Service{
		store: envStore,
		gcm:   gcm,
	}, nil
}

func (s *Service) encryptAndMask(plainValue string) (encValue, masked string, err error) {
	encValue, err = crypto.EncryptGCM(s.gcm, plainValue)
	if err != nil {
		return "", "", fmt.Errorf("encrypt env value: %w", err)
	}
	return encValue, crypto.Mask(plainValue), nil
}

func validateScope(scope, scopeID string) error {
	switch scope {
	case ScopeBee, ScopeWorker:
	default:
		return apperr.New("env_invalid_scope",
			fmt.Sprintf("invalid scope %q: must be one of bee, worker", scope)).
			WithParams(map[string]any{"scope": scope}).Wrapping(ErrValidation)
	}
	if scopeID == "" {
		return apperr.New("env_scope_id_required",
			fmt.Sprintf("scope_id is required for scope %q", scope)).
			WithParams(map[string]any{"scope": scope}).Wrapping(ErrValidation)
	}
	return nil
}

func (s *Service) Create(scope, scopeID, key, plainValue string) (*model.EnvConfig, error) {
	if key == reservedKey {
		return nil, apperr.New("env_reserved_key",
			fmt.Sprintf("%s is reserved and cannot be set", reservedKey)).
			WithParams(map[string]any{"key": reservedKey}).Wrapping(ErrValidation)
	}

	if err := validateScope(scope, scopeID); err != nil {
		return nil, err
	}

	encValue, masked, err := s.encryptAndMask(plainValue)
	if err != nil {
		return nil, err
	}

	cfg := &model.EnvConfig{
		Scope:    scope,
		ScopeID:  &scopeID,
		Key:      key,
		EncValue: encValue,
		Masked:   masked,
	}

	if err := s.store.Create(cfg); err != nil {
		return nil, fmt.Errorf("create env config: %w", err)
	}

	return cfg, nil
}

func (s *Service) getEditable(id string) (*model.EnvConfig, error) {
	existing, err := s.store.Get(id)
	if err != nil {
		return nil, fmt.Errorf("get env config: %w", err)
	}
	if existing == nil {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if existing.Key == reservedKey {
		return nil, apperr.New("env_reserved_key",
			fmt.Sprintf("%s is reserved", reservedKey)).
			WithParams(map[string]any{"key": reservedKey}).Wrapping(ErrValidation)
	}
	return existing, nil
}

func (s *Service) UpdateValue(id, plainValue string) error {
	// getEditable guards against updating a non-existent or reserved-key record;
	// the fetched record itself is not needed here.
	if _, err := s.getEditable(id); err != nil {
		return err
	}

	encValue, masked, err := s.encryptAndMask(plainValue)
	if err != nil {
		return err
	}

	if err := s.store.Update(id, encValue, masked); err != nil {
		return fmt.Errorf("update env config: %w", err)
	}

	return nil
}

func (s *Service) List(scope, scopeID string) ([]*model.EnvConfig, error) {
	if err := validateScope(scope, scopeID); err != nil {
		return nil, err
	}
	return s.store.List(scope, scopeID)
}

func (s *Service) Delete(id string) error {
	// getEditable guards against deleting a reserved-key record;
	// the fetched record itself is not needed here.
	if _, err := s.getEditable(id); err != nil {
		return err
	}
	return s.store.Delete(id)
}

func (s *Service) ResolveWorkerEnv(workerID string) ([]string, error) {
	return s.resolve(ScopeWorker, workerID)
}

func (s *Service) ResolveBeeEnv(beeID string) ([]string, error) {
	return s.resolve(ScopeBee, beeID)
}

func (s *Service) resolve(scope, scopeID string) ([]string, error) {
	envs, err := s.store.List(scope, scopeID)
	if err != nil {
		return nil, err
	}
	return s.decrypt(envs)
}

func (s *Service) decrypt(envs []*model.EnvConfig) ([]string, error) {
	result := make([]string, 0, len(envs))
	for _, cfg := range envs {
		plainVal, err := crypto.DecryptGCM(s.gcm, cfg.EncValue)
		if err != nil {
			return nil, fmt.Errorf("decrypt env value for key %s: %w", cfg.Key, err)
		}
		result = append(result, cfg.Key+"="+plainVal)
	}
	sort.Strings(result)
	return result, nil
}
