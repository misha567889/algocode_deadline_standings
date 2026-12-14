package data_processors

import (
	"algocode_deadline_standings/configs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func deadlineTestConfig(t *testing.T, data, deadline string) *configs.Config {
	t.Helper()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(data))
	}))
	t.Cleanup(upstream.Close)
	path := filepath.Join(t.TempDir(), "deadline.yaml")
	if err := os.WriteFile(path, []byte(deadline), 0600); err != nil {
		t.Fatal(err)
	}
	return &configs.Config{
		SubmitsLink: upstream.URL, DeadlineFilepath: path,
		FullSolveText: "готово", NotSolvedText: "не готово",
		UnsolvedBorders: []*configs.UnsolvedBorder{{Count: 0, Color: "green"}, {Count: 100, Color: "red"}},
	}
}

func TestDeadlineMinimumAndRequired(t *testing.T) {
	data := `{
		"users": [
			{"id": 1, "name": "Альфа Анна"},
			{"id": 2, "name": "Бета Борис"},
			{"id": 3, "name": "Гамма Глеб"},
			{"id": 4, "name": "Дельта Дарья"},
			{"id": 5, "name": "Эпсилон Егор"}
		],
		"contests": [{
			"title": "Тур", "problems": [{"short": "A"}, {"short": "B"}, {"short": "C"}, {"short": "D"}, {"short": "E"}],
			"users": {
				"1": [{"score": 1}, {"score": 1}, {"score": 1}, {"score": 0}, {"score": 0}],
				"2": [{"score": 0}, {"score": 1}, {"score": 1}, {"score": 1}, {"score": 0}],
				"3": [{"score": 1}, {"score": 0}, {"score": 0}, {"score": 0}, {"score": 1}],
				"4": [{"score": 1}, {"score": 1}, {"score": 1}, {"score": 1}, {"score": 0}]
			}
		}, {
			"title": "Вне дедлайна", "problems": [{"short": "A"}],
			"users": {"3": [{"score": 1}]}
		}]
	}`
	config := deadlineTestConfig(t, data, "deadline:\n  Тур: [A, B, C, D]\nrequired_problems:\n  Тур: [A]\n")
	for _, test := range []struct {
		name      string
		minimum   int
		remaining []int
	}{
		{"minimum counts all contests and tasks", 3, []int{0, 0, 0, 0, 3}},
		{"outside deadline counts", 2, []int{0, 0, 0, 0, 2}},
		{"zero still requires the whole deadline", 0, []int{0, 0, 0, 0, 0}},
		{"minimum exceeds deadline size", 5, []int{2, 2, 2, 1, 5}},
	} {
		t.Run(test.name, func(t *testing.T) {
			config.MinimumSolved = test.minimum
			titles, users, err := GetDeadlineResults(config)
			if err != nil {
				t.Fatal(err)
			}
			if len(titles) != 1 || len(users) != 5 {
				t.Fatalf("got %d contests and %d users", len(titles), len(users))
			}
			unsolved := []string{"1", "1", "3", "0", "4"}
			requiredRemaining := []int{1, 1, 3, 0, 4}
			for i, user := range users {
				status := config.NotSolvedText
				color := "red"
				if test.remaining[i] == 0 && requiredRemaining[i] == 0 {
					status = config.FullSolveText
					color = "green"
				}
				if user.UserID != i+1 || user.MinimumRemaining != test.remaining[i] || user.StatusText != status {
					t.Errorf("user %d: got ID=%d remaining=%d status=%q", i+1, user.UserID, user.MinimumRemaining, user.StatusText)
				}
				if user.DeadlineRemaining != requiredRemaining[i] {
					t.Errorf("user %d: got %d deadline tasks remaining, want %d", i+1, user.DeadlineRemaining, requiredRemaining[i])
				}
				if user.RemainingColor != color {
					t.Errorf("user %d: got color %q, want %q", i+1, user.RemainingColor, color)
				}
				if len(user.Values) != 2 || user.Values[0].Value != unsolved[i] {
					t.Errorf("user %d: original unsolved column or contest alignment changed", i+1)
				}
			}
			stats, err := CreateStatistics(config, users)
			if err != nil || len(stats) != 4 || stats[1].Count != 2 {
				t.Fatalf("unsolved statistics changed: %v, %v", stats, err)
			}
		})
	}
}

func TestIncompleteResultsOutsideDeadline(t *testing.T) {
	for _, results := range []string{"[]", "[null]"} {
		t.Run(results, func(t *testing.T) {
			data := `{"users": [{"id": 1, "name": "Альфа Анна"}], "contests": [{"title": "Тур", "problems": [{"short": "A"}], "users": {"1": ` + results + `}}]}`
			config := deadlineTestConfig(t, data, "deadline: {}")
			config.MinimumSolved = 1
			_, users, err := GetDeadlineResults(config)
			if err == nil || users != nil {
				t.Fatalf("expected incomplete source data to fail, got %v, %v", users, err)
			}
		})
	}
}

func TestInvalidDeadlineDoesNotProduceStatus(t *testing.T) {
	data := `{"users": [{"id": 1, "name": "Альфа Анна"}], "contests": [{"title": "Тур", "problems": [{"short": "A"}], "users": {"1": [{"score": 1}]}}]}`
	for _, test := range []struct {
		name, deadline string
		minimum        int
	}{
		{"unknown contest", "deadline: {Нет: [A]}", 0},
		{"unknown problem", "deadline: {Тур: [B]}", 0},
		{"negative minimum", "deadline: {Тур: [A]}", -1},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := deadlineTestConfig(t, data, test.deadline)
			config.MinimumSolved = test.minimum
			_, users, err := GetDeadlineResults(config)
			if err == nil || users != nil {
				t.Fatalf("expected an error without participant statuses, got %v, %v", users, err)
			}
		})
	}
}
