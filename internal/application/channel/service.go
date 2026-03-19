package channel

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"

	"github.com/longkeyy/coding-plan-admin/internal/domain/channel"
	"github.com/longkeyy/coding-plan-admin/internal/infrastructure/adapter"
)

type Service struct {
	repo          channel.Repository
	encryptionKey []byte
}

func NewService(repo channel.Repository, encryptionKey string) *Service {
	key := []byte(encryptionKey)
	if len(key) < 32 {
		padded := make([]byte, 32)
		copy(padded, key)
		key = padded
	}
	return &Service{repo: repo, encryptionKey: key[:32]}
}

type CreateInput struct {
	Name             string
	Type             channel.ProviderType
	BaseURL          string
	AnthropicBaseURL string
	APIKey           string
	Models           []string
	ExtraHeaders     map[string]string
	ForceModel       string
	ForceUserID      string
	Weight           int
	Priority         int
	Status           *int // nil = don't change (for update), non-nil = set value
}

func (s *Service) Create(ctx context.Context, in CreateInput) (*channel.Channel, error) {
	if in.Name == "" {
		return nil, errors.New("name is required")
	}
	if in.APIKey == "" {
		return nil, errors.New("api_key is required")
	}

	encrypted, err := s.encrypt(in.APIKey)
	if err != nil {
		return nil, fmt.Errorf("encrypt api key: %w", err)
	}

	if in.Weight <= 0 {
		in.Weight = 1
	}
	baseURL := in.BaseURL
	if baseURL == "" {
		baseURL = in.Type.DefaultURL()
	}

	ch := &channel.Channel{
		Name:             in.Name,
		Type:             in.Type,
		BaseURL:          baseURL,
		AnthropicBaseURL: in.AnthropicBaseURL,
		APIKey:           encrypted,
		Models:           in.Models,
		ExtraHeaders:     in.ExtraHeaders,
		ForceModel:       in.ForceModel,
		ForceUserID:      in.ForceUserID,
		Weight:           in.Weight,
		Priority:         in.Priority,
		Status:           1,
	}
	if err := s.repo.Save(ctx, ch); err != nil {
		return nil, err
	}
	return ch, nil
}

func (s *Service) Update(ctx context.Context, id uint, in CreateInput) (*channel.Channel, error) {
	ch, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if ch == nil {
		return nil, errors.New("channel not found")
	}

	ch.Name = in.Name
	ch.Type = in.Type
	ch.BaseURL = in.BaseURL
	ch.AnthropicBaseURL = in.AnthropicBaseURL
	ch.Models = in.Models
	ch.ExtraHeaders = in.ExtraHeaders
	ch.ForceModel = in.ForceModel
	ch.ForceUserID = in.ForceUserID
	ch.Weight = in.Weight
	ch.Priority = in.Priority
	if in.Status != nil {
		ch.Status = *in.Status
	}

	if in.APIKey != "" {
		encrypted, err := s.encrypt(in.APIKey)
		if err != nil {
			return nil, fmt.Errorf("encrypt api key: %w", err)
		}
		ch.APIKey = encrypted
	}

	if err := s.repo.Save(ctx, ch); err != nil {
		return nil, err
	}
	return ch, nil
}

// SetStatus enables (1) or disables (0) a channel.
func (s *Service) SetStatus(ctx context.Context, id uint, status int) error {
	ch, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if ch == nil {
		return errors.New("channel not found")
	}
	ch.Status = status
	return s.repo.Save(ctx, ch)
}

func (s *Service) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]*channel.Channel, error) {
	return s.repo.List(ctx)
}

func (s *Service) Test(ctx context.Context, id uint) error {
	ch, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if ch == nil {
		return errors.New("channel not found")
	}

	decrypted, err := s.Decrypt(ch.APIKey)
	if err != nil {
		return fmt.Errorf("decrypt api key: %w", err)
	}
	testCh := *ch
	testCh.APIKey = decrypted

	adpt := adapter.NewAdapter(&testCh)
	return adpt.Test(ctx)
}

// DecryptChannel returns a copy of the channel with decrypted API key
func (s *Service) DecryptChannel(ctx context.Context, id uint) (*channel.Channel, error) {
	ch, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if ch == nil {
		return nil, errors.New("channel not found")
	}
	decrypted, err := s.Decrypt(ch.APIKey)
	if err != nil {
		return nil, err
	}
	copy := *ch
	copy.APIKey = decrypted
	return &copy, nil
}

func (s *Service) encrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func (s *Service) Decrypt(encoded string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		// Might be unencrypted (legacy), return as-is
		return encoded, nil
	}
	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(data) < gcm.NonceSize() {
		return encoded, nil // not encrypted
	}
	nonce, ciphertext := data[:gcm.NonceSize()], data[gcm.NonceSize():]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return encoded, nil
	}
	return string(plaintext), nil
}
