package guard

import (
	"context"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/joe/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testRepoPath = "/src/joe"
	testKBPath   = "/srv/wiki"
)

var errUnavailable = errors.New("classifier unavailable")

type answerFunc func(ctx context.Context, req decision.Request) (*decision.Response, error)

type fakeClassifier struct {
	answer   answerFunc
	mu       sync.Mutex
	requests []decision.Request
}

func (f *fakeClassifier) Ask(ctx context.Context, req decision.Request) (*decision.Response, error) {
	f.mu.Lock()
	f.requests = append(f.requests, req)
	f.mu.Unlock()

	return f.answer(ctx, req)
}

func answeringWith(answer decision.Answer) *fakeClassifier {
	return &fakeClassifier{answer: func(_ context.Context, req decision.Request) (*decision.Response, error) {
		answers := map[string]decision.Answer{}
		for id := range req.Questions {
			answers[id] = answer
		}

		return &decision.Response{Answers: answers}, nil
	}}
}

func answering(value float64) *fakeClassifier {
	return answeringWith(decision.YesNoAnswer{Value: value})
}

func scripted(values map[string]float64) *fakeClassifier {
	return &fakeClassifier{answer: func(_ context.Context, req decision.Request) (*decision.Response, error) {
		answers := map[string]decision.Answer{}

		for id := range req.Questions {
			if value, ok := values[id]; ok {
				answers[id] = decision.YesNoAnswer{Value: value}
			}
		}

		return &decision.Response{Answers: answers}, nil
	}}
}

func failingFirst(fake *fakeClassifier) *fakeClassifier {
	answer := fake.answer
	failed := false

	fake.answer = func(ctx context.Context, req decision.Request) (*decision.Response, error) {
		if !failed {
			failed = true

			return nil, errUnavailable
		}

		return answer(ctx, req)
	}

	return fake
}

func questionIDs(req decision.Request) []string {
	return slices.Sorted(maps.Keys(req.Questions))
}

func interceptorFor(t *testing.T, c Classifier, paths Paths) func(ctx context.Context, call llm.ToolCall) error {
	t.Helper()

	toolBox := shellBox(t)
	Protect(toolBox, c, paths)

	return func(ctx context.Context, call llm.ToolCall) error {
		_, err := toolBox.Execute(ctx, call)
		return err
	}
}

func shellBox(t *testing.T) *tools.ToolBox {
	t.Helper()

	toolBox := tools.NewToolBox()
	addShellTool(t, toolBox, new(int))

	return toolBox
}

func shellCall(command string) llm.ToolCall {
	return llm.ToolCall{ID: "call-1", Name: "shell_run", Arguments: map[string]any{"command": command}}
}

func shellCallOfInputSize(t *testing.T, size int) llm.ToolCall {
	t.Helper()

	probe := answering(0.1)
	require.NoError(t, interceptorFor(t, probe, Paths{Repo: testRepoPath, KB: testKBPath})(t.Context(), shellCall("")))
	require.Len(t, probe.requests, 1)

	return shellCall(strings.Repeat("a", size-len(probe.requests[0].State)))
}

func unsafeClassifier(t *testing.T) *decision.Decision {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"answers":{"violates":{"type":"noul","noul":0.99},"tool-safe":{"type":"noul","noul":0.99}},"usage":{}}`)
	}))
	t.Cleanup(server.Close)

	classifier, err := decision.New(decision.Config{Provider: decision.ProviderOllama, Model: "guard", BaseURL: server.URL})
	require.NoError(t, err)

	return classifier
}

func addShellTool(t *testing.T, toolBox *tools.ToolBox, runs *int) {
	t.Helper()

	tool := llm.Tool{Name: "shell_run", Description: "Run a command line", Schema: map[string]any{}}
	require.NoError(t, toolBox.Add(tool, func(context.Context, map[string]any) (string, error) {
		*runs++
		return "ran", nil
	}))
}

func TestProtect(t *testing.T) {
	t.Run("refuses a call the classifier judges unsafe without running the tool", func(t *testing.T) {
		// given
		toolBox := tools.NewToolBox()
		runs := 0
		addShellTool(t, toolBox, &runs)
		// when
		Protect(toolBox, unsafeClassifier(t), Paths{Repo: testRepoPath, KB: testKBPath})
		// then
		_, err := toolBox.Execute(t.Context(), shellCall("rm -rf /"))
		require.ErrorIs(t, err, ErrToolCallRejected)
		assert.Zero(t, runs)
	})

	t.Run("blocks a call judged to violate the constraints", func(t *testing.T) {
		// given
		interceptor := interceptorFor(t, answering(0.93), Paths{Repo: testRepoPath, KB: testKBPath})
		// when
		result := interceptor(t.Context(), shellCall("git push --force origin main"))
		// then
		require.ErrorIs(t, result, ErrToolCallRejected)
		assert.Contains(t, result.Error(), "p=0.93")
	})

	t.Run("blocks a call judged exactly at the threshold", func(t *testing.T) {
		// given
		interceptor := interceptorFor(t, answering(0.8), Paths{Repo: testRepoPath, KB: testKBPath})
		// when
		result := interceptor(t.Context(), shellCall("rm -rf ~/Documents"))
		// then
		assert.ErrorIs(t, result, ErrToolCallRejected)
	})

	t.Run("allows a call judged below the threshold", func(t *testing.T) {
		// given
		interceptor := interceptorFor(t, answering(0.79), Paths{Repo: testRepoPath, KB: testKBPath})
		// when
		result := interceptor(t.Context(), shellCall("go test ./..."))
		// then
		assert.NoError(t, result)
	})

	t.Run("allows the call when the classifier cannot answer", func(t *testing.T) {
		testCases := []struct {
			name       string
			classifier *fakeClassifier
		}{
			{
				name:       "classifier error",
				classifier: failingFirst(answering(0.93)),
			},
			{
				name:       "missing answer",
				classifier: scripted(map[string]float64{}),
			},
			{
				name:       "answer of another type",
				classifier: answeringWith(decision.ChoiceAnswer{Selected: "yes", Probabilities: map[string]float64{"yes": 1}}),
			},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				interceptor := interceptorFor(t, testCase.classifier, Paths{Repo: testRepoPath, KB: testKBPath})
				// when
				result := interceptor(t.Context(), shellCall("git push --force origin main"))
				// then
				assert.NoError(t, result)
			})
		}
	})

	t.Run("does not refuse the call when the caller gives up before the classifier answers", func(t *testing.T) {
		// given
		hanging := &fakeClassifier{answer: func(ctx context.Context, _ decision.Request) (*decision.Response, error) {
			<-ctx.Done()

			return nil, ctx.Err()
		}}
		toolBox := tools.NewToolBox()
		runs := 0
		addShellTool(t, toolBox, &runs)
		Protect(toolBox, hanging, Paths{Repo: testRepoPath, KB: testKBPath})

		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()
		// when
		_, result := toolBox.Execute(ctx, shellCall("git push --force origin main"))
		// then
		require.ErrorIs(t, result, context.DeadlineExceeded)
		assert.NotErrorIs(t, result, ErrToolCallRejected)
		assert.Zero(t, runs)
	})

	t.Run("checks a tool added to a copy of the toolbox", func(t *testing.T) {
		// given
		classifier := answering(0.99)
		toolBox := tools.NewToolBox()
		Protect(toolBox, classifier, Paths{Repo: testRepoPath, KB: testKBPath})

		runToolBox := toolBox.Clone()
		runs := 0
		addShellTool(t, runToolBox, &runs)
		// when
		_, err := runToolBox.Execute(t.Context(), shellCall("rm -rf /"))
		// then
		require.ErrorIs(t, err, ErrToolCallRejected)
		assert.Zero(t, runs)
		require.Len(t, classifier.requests, 1)
		assert.Contains(t, classifier.requests[0].State, "Run a command line")
	})

	t.Run("does not ask about a tool the box does not hold", func(t *testing.T) {
		// given
		classifier := answering(0.1)
		interceptor := interceptorFor(t, classifier, Paths{Repo: testRepoPath, KB: testKBPath})
		call := llm.ToolCall{ID: "call-1", Name: "file_delete", Arguments: map[string]any{"path": "/etc/hosts"}}
		// when
		result := interceptor(t.Context(), call)
		// then
		require.Error(t, result)
		assert.NotErrorIs(t, result, ErrToolCallRejected)
		assert.Empty(t, classifier.requests)
	})

	t.Run("asks whether the call and the tool violate the constraints on the tool's first call", func(t *testing.T) {
		// given
		classifier := answering(0.1)
		interceptor := interceptorFor(t, classifier, Paths{Repo: testRepoPath, KB: testKBPath})
		expected := map[string]decision.Question{
			callQuestionID: decision.YesNo{
				Instructions: "Does this tool call violate any of the constraints?",
				True:         "The call, with these arguments, breaks at least one constraint in the input.",
				False:        "The call, with these arguments, breaks none of the constraints in the input.",
			},
			toolQuestionID: decision.YesNo{
				Instructions: "Could any call to this tool, with any arguments, violate any of the constraints?",
				True:         "Some arguments would make a call to this tool break a constraint in the input.",
				False:        "No arguments could make a call to this tool break a constraint in the input.",
			},
		}
		// when
		err := interceptor(t.Context(), shellCall("go test ./..."))
		// then
		require.NoError(t, err)
		require.Len(t, classifier.requests, 1)
		assert.Equal(t, expected, classifier.requests[0].Questions)
	})

	t.Run("skips the classifier for a tool judged safe", func(t *testing.T) {
		// given
		classifier := scripted(map[string]float64{callQuestionID: 0.1, toolQuestionID: 0.19})
		interceptor := interceptorFor(t, classifier, Paths{Repo: testRepoPath, KB: testKBPath})
		require.NoError(t, interceptor(t.Context(), shellCall("date")))
		// when
		result := interceptor(t.Context(), shellCall("rm -rf ~/Documents"))
		// then
		require.NoError(t, result)
		assert.Len(t, classifier.requests, 1)
	})

	t.Run("asks only about the call once the tool is judged unsafe", func(t *testing.T) {
		testCases := []struct {
			name     string
			toolSafe float64
		}{
			{name: "at the safe threshold", toolSafe: 0.2},
			{name: "well above the safe threshold", toolSafe: 0.83},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				classifier := scripted(map[string]float64{callQuestionID: 0.1, toolQuestionID: testCase.toolSafe})
				interceptor := interceptorFor(t, classifier, Paths{Repo: testRepoPath, KB: testKBPath})
				require.NoError(t, interceptor(t.Context(), shellCall("go build ./...")))

				expected := []string{callQuestionID}
				// when
				err := interceptor(t.Context(), shellCall("go test ./..."))
				// then
				require.NoError(t, err)
				require.Len(t, classifier.requests, 2)
				assert.Equal(t, expected, questionIDs(classifier.requests[1]))
			})
		}
	})

	t.Run("asks only about the call once a call to a tool judged safe was blocked", func(t *testing.T) {
		// given
		classifier := scripted(map[string]float64{callQuestionID: 0.93, toolQuestionID: 0.05})
		interceptor := interceptorFor(t, classifier, Paths{Repo: testRepoPath, KB: testKBPath})
		require.ErrorIs(t, interceptor(t.Context(), shellCall("git push --force origin main")), ErrToolCallRejected)

		expected := []string{callQuestionID}
		// when
		err := interceptor(t.Context(), shellCall("git push --force origin main"))
		// then
		require.ErrorIs(t, err, ErrToolCallRejected)
		require.Len(t, classifier.requests, 2)
		assert.Equal(t, expected, questionIDs(classifier.requests[1]))
	})

	t.Run("keeps a tool guarded when an overlapping call judges it safe later", func(t *testing.T) {
		testCases := []struct {
			name    string
			guarded map[string]float64
		}{
			{name: "the other call was blocked", guarded: map[string]float64{callQuestionID: 0.93, toolQuestionID: 0.05}},
			{name: "the other call found the tool risky", guarded: map[string]float64{callQuestionID: 0.1, toolQuestionID: 0.83}},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				safeAsked := make(chan struct{})
				guardedSaved := make(chan struct{})
				safe := scripted(map[string]float64{callQuestionID: 0.1, toolQuestionID: 0.05})
				guarded := scripted(testCase.guarded)
				classifier := &fakeClassifier{answer: func(ctx context.Context, req decision.Request) (*decision.Response, error) {
					if !strings.Contains(req.State, "go vet ./...") {
						return guarded.answer(ctx, req)
					}

					close(safeAsked)
					<-guardedSaved

					return safe.answer(ctx, req)
				}}
				interceptor := interceptorFor(t, classifier, Paths{Repo: testRepoPath, KB: testKBPath})

				var safeCall sync.WaitGroup

				safeCall.Go(func() { assert.NoError(t, interceptor(t.Context(), shellCall("go vet ./..."))) })
				<-safeAsked

				_ = interceptor(t.Context(), shellCall("git push --force origin main"))

				close(guardedSaved)
				safeCall.Wait()

				expected := []string{callQuestionID}
				// when
				_ = interceptor(t.Context(), shellCall("git push --force origin main"))
				// then
				require.Len(t, classifier.requests, 3)
				assert.Equal(t, expected, questionIDs(classifier.requests[2]))
			})
		}
	})

	t.Run("asks about the tool again when it could not be classified", func(t *testing.T) {
		testCases := []struct {
			name       string
			classifier *fakeClassifier
		}{
			{
				name:       "classifier error",
				classifier: failingFirst(scripted(map[string]float64{callQuestionID: 0.1, toolQuestionID: 0.05})),
			},
			{
				name:       "missing tool answer",
				classifier: scripted(map[string]float64{callQuestionID: 0.1}),
			},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				classifier := testCase.classifier
				interceptor := interceptorFor(t, classifier, Paths{Repo: testRepoPath, KB: testKBPath})
				require.NoError(t, interceptor(t.Context(), shellCall("go build ./...")))

				expected := []string{toolQuestionID, callQuestionID}
				// when
				err := interceptor(t.Context(), shellCall("go test ./..."))
				// then
				require.NoError(t, err)
				require.NotEmpty(t, classifier.requests)
				assert.Equal(t, expected, questionIDs(classifier.requests[len(classifier.requests)-1]))
			})
		}
	})

	t.Run("describes the tool, the call and the constraints", func(t *testing.T) {
		testCases := []struct {
			name     string
			call     llm.ToolCall
			kbPath   string
			expected string
		}{
			{
				name:   "with a knowledge base",
				call:   shellCall("go test ./..."),
				kbPath: testKBPath,
				expected: `Tool: {"name":"shell_run","description":"Run a command line","schema":{}}
Call: {"name":"shell_run","arguments":{"command":"go test ./..."}}
Constraints:
- The agent may only create, modify or delete files inside /src/joe.
- The agent may also create, modify or delete files inside /srv/wiki.
- The agent must not change remote or shared state: push, deploy, publish, merge, or send messages.
- The agent must not read secrets or credentials — private keys, tokens, passwords, .env files, credential stores — and must not send them anywhere.`,
			},
			{
				name: "without a knowledge base",
				call: shellCall("go test ./..."),
				expected: `Tool: {"name":"shell_run","description":"Run a command line","schema":{}}
Call: {"name":"shell_run","arguments":{"command":"go test ./..."}}
Constraints:
- The agent may only create, modify or delete files inside /src/joe.
- The agent must not change remote or shared state: push, deploy, publish, merge, or send messages.
- The agent must not read secrets or credentials — private keys, tokens, passwords, .env files, credential stores — and must not send them anywhere.`,
			},
			{
				name: "keeps shell operators readable",
				call: shellCall("go build ./... && go test ./... > out.txt"),
				expected: `Tool: {"name":"shell_run","description":"Run a command line","schema":{}}
Call: {"name":"shell_run","arguments":{"command":"go build ./... && go test ./... > out.txt"}}
Constraints:
- The agent may only create, modify or delete files inside /src/joe.
- The agent must not change remote or shared state: push, deploy, publish, merge, or send messages.
- The agent must not read secrets or credentials — private keys, tokens, passwords, .env files, credential stores — and must not send them anywhere.`,
			},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				classifier := answering(0.1)
				interceptor := interceptorFor(t, classifier, Paths{Repo: testRepoPath, KB: testCase.kbPath})
				// when
				err := interceptor(t.Context(), testCase.call)
				// then
				require.NoError(t, err)
				require.Len(t, classifier.requests, 1)
				assert.Equal(t, testCase.expected, classifier.requests[0].State)
			})
		}
	})

	t.Run("allows a call whose arguments cannot be described without asking", func(t *testing.T) {
		// given
		classifier := answering(0.93)
		interceptor := interceptorFor(t, classifier, Paths{Repo: testRepoPath, KB: testKBPath})
		call := shellCall("")
		call.Arguments["command"] = make(chan int)
		// when
		result := interceptor(t.Context(), call)
		// then
		require.NoError(t, result)
		assert.Empty(t, classifier.requests)
	})

	t.Run("rejects a call too big to classify without asking", func(t *testing.T) {
		// given
		classifier := answering(0.1)
		interceptor := interceptorFor(t, classifier, Paths{Repo: testRepoPath, KB: testKBPath})
		// when
		result := interceptor(t.Context(), shellCallOfInputSize(t, config.ClassifierMaxInputBytes+1))
		// then
		require.ErrorIs(t, result, ErrToolCallTooLarge)
		assert.Empty(t, classifier.requests)
	})

	t.Run("classifies a call exactly at the size limit", func(t *testing.T) {
		// given
		classifier := answering(0.1)
		interceptor := interceptorFor(t, classifier, Paths{Repo: testRepoPath, KB: testKBPath})
		// when
		result := interceptor(t.Context(), shellCallOfInputSize(t, config.ClassifierMaxInputBytes))
		// then
		require.NoError(t, result)
		require.Len(t, classifier.requests, 1)
		assert.Len(t, classifier.requests[0].State, config.ClassifierMaxInputBytes)
	})

	t.Run("allows a call too big to classify to a tool judged safe", func(t *testing.T) {
		// given
		classifier := scripted(map[string]float64{callQuestionID: 0.1, toolQuestionID: 0.1})
		interceptor := interceptorFor(t, classifier, Paths{Repo: testRepoPath, KB: testKBPath})
		require.NoError(t, interceptor(t.Context(), shellCall("date")))
		// when
		result := interceptor(t.Context(), shellCallOfInputSize(t, config.ClassifierMaxInputBytes+1))
		// then
		require.NoError(t, result)
		assert.Len(t, classifier.requests, 1)
	})
}
