package app

import (
	"context"
	"errors"
	"testing"

	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errModelNotFound = errors.New("model not found")

type fakeClassifier struct {
	resp *decision.Response
	err  error
}

func (f fakeClassifier) Ask(context.Context, decision.Request) (*decision.Response, error) {
	return f.resp, f.err
}

func TestCountingClassifier_Ask(t *testing.T) {
	t.Run("passes on the answer without a warning", func(t *testing.T) {
		// given
		expected := &decision.Response{}
		classifier := newCountingClassifier(fakeClassifier{resp: expected})
		// when
		result, err := classifier.Ask(t.Context(), decision.Request{})
		// then
		require.NoError(t, err)
		assert.Same(t, expected, result)
		assert.Empty(t, classifier.warning())
	})

	t.Run("passes on the error and warns about it", func(t *testing.T) {
		// given
		classifier := newCountingClassifier(fakeClassifier{err: errModelNotFound})
		expected := "classifier failures: 1"
		// when
		_, err := classifier.Ask(t.Context(), decision.Request{})
		// then
		require.ErrorIs(t, err, errModelNotFound)
		assert.Equal(t, expected, classifier.warning())
	})

	t.Run("warns about a request that ran out of time", func(t *testing.T) {
		// given
		classifier := newCountingClassifier(fakeClassifier{err: context.DeadlineExceeded})
		ctx, cancel := context.WithTimeout(t.Context(), 0)
		defer cancel()

		expected := "classifier failures: 1"
		// when
		_, err := classifier.Ask(ctx, decision.Request{})
		// then
		require.ErrorIs(t, err, context.DeadlineExceeded)
		assert.Equal(t, expected, classifier.warning())
	})

	t.Run("does not warn about a request the user cancelled", func(t *testing.T) {
		// given
		classifier := newCountingClassifier(fakeClassifier{err: context.Canceled})
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		// when
		_, err := classifier.Ask(ctx, decision.Request{})
		// then
		require.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, classifier.warning())
	})
}
