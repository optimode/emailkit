package check_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/optimode/emailkit/check"
	"github.com/optimode/emailkit/internal/parse"
)

func TestDomainChecker(t *testing.T) {
	ctx := context.Background()

	t.Run("typo detection with default providers", func(t *testing.T) {
		c := check.NewDomainChecker(check.DomainConfig{
			CheckTypos:    true,
			TypoThreshold: 2,
		})

		tests := []struct {
			email    string
			expected string
		}{
			{"user@gmall.com", "gmail.com"},
			{"user@hotmial.com", "hotmail.com"},
			{"user@gmail.com", ""}, // exact match
		}

		for _, tt := range tests {
			t.Run(tt.email, func(t *testing.T) {
				parsed := parse.NewEmail(tt.email)
				result := c.Check(ctx, parsed)
				assert.True(t, result.Passed)
				assert.Equal(t, tt.expected, result.Suggestion)
			})
		}
	})

	t.Run("typo detection with additional providers", func(t *testing.T) {
		c := check.NewDomainChecker(check.DomainConfig{
			CheckTypos:               true,
			TypoThreshold:            2,
			AdditionalKnownProviders: []string{"yahoo.es"},
		})

		tests := []struct {
			email    string
			expected string
		}{
			{"user@yahoo.es", ""},
			{"user@yahooo.es", "yahoo.es"},
			{"user@gmail.com", ""},          // still matches default
			{"user@gmall.com", "gmail.com"}, // still matches default
		}

		for _, tt := range tests {
			t.Run(tt.email, func(t *testing.T) {
				parsed := parse.NewEmail(tt.email)
				result := c.Check(ctx, parsed)
				assert.True(t, result.Passed)
				assert.Equal(t, tt.expected, result.Suggestion)
			})
		}
	})

	t.Run("disposable check", func(t *testing.T) {
		c := check.NewDomainChecker(check.DomainConfig{
			CheckDisposable: true,
		})

		// 10minutemail.com is a known disposable domain
		parsed := parse.NewEmail("user@10minutemail.com")
		result := c.Check(ctx, parsed)
		assert.False(t, result.Passed)
		assert.Contains(t, result.Details, "disposable")
	})
}
