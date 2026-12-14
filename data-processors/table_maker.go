package data_processors

import (
	"algocode_deadline_standings/algocode"
	"algocode_deadline_standings/configs"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func GetDeadlineResults(config *configs.Config) ([]*CriterionTitle, []*UserValues, error) {
	criterionTitles := make([]*CriterionTitle, 0)

	var usersValues []*UserValues
	data := algocode.GetSubmitsData(config.SubmitsLink)
	if data == nil {
		slog.Error("Submits data is nil")
		return nil, nil, &DeadlineResultsError{Reason: "Submits data is nil"}
	}

	result := make(map[string]*UnsolvedData, len(data.Users))

	for _, user := range data.Users {
		result[strconv.Itoa(user.Id)] = &UnsolvedData{}
	}

	needProblems := configs.ParseDeadlineProblems(config.DeadlineFilepath)
	for contestTitle, problems := range needProblems.Problems {
		if len(problems) == 0 {
			continue
		}
		if !slices.ContainsFunc(data.Contests, func(contest *algocode.Contest) bool {
			return contest.Title == contestTitle
		}) {
			return nil, nil, &DeadlineResultsError{Reason: fmt.Sprintf("Contest %q not found", contestTitle)}
		}
	}
	if config.MinimumSolved < 0 {
		return nil, nil, &DeadlineResultsError{Reason: "minimum_solved must be non-negative"}
	}

	for _, contest := range data.Contests {
		// The overall minimum includes tasks outside the deadline too.
		for _, user := range data.Users {
			userID := strconv.Itoa(user.Id)
			problems, participated := contest.Users[userID]
			if participated && len(problems) != len(contest.Problems) {
				return nil, nil, &DeadlineResultsError{Reason: fmt.Sprintf("Incomplete results for user %s in contest %q", userID, contest.Title)}
			}
			for _, problem := range problems {
				if problem == nil {
					return nil, nil, &DeadlineResultsError{Reason: fmt.Sprintf("Missing result for user %s in contest %q", userID, contest.Title)}
				}
				if problem.Score != 0 {
					result[userID].solved++
				}
			}
		}
		needProblemsInds := make([]int, len(needProblems.Problems[contest.Title]))
		if len(needProblemsInds) == 0 {
			continue
		}
		criterionTitles = append(criterionTitles, &CriterionTitle{
			Title:    contest.Title,
			EjudgeId: contest.EjudgeId,
		})
		for ind, needProblem := range needProblems.Problems[contest.Title] {
			problemInd := slices.IndexFunc(contest.Problems, func(problem *algocode.Problem) bool {
				return problem.Short == needProblem
			})
			if problemInd == -1 {
				return nil, nil, &DeadlineResultsError{Reason: fmt.Sprintf("Problem %q not found in %q", needProblem, contest.Title)}
			}
			needProblemsInds[ind] = problemInd
		}
		for _, user := range data.Users {
			userID := strconv.Itoa(user.Id)
			problems, participated := contest.Users[userID]
			problemsFromContest := &ProblemsFromContest{
				ContestTitle: contest.Title,
				Problems:     make([]string, 0),
			}
			for indInNeedProblems, needProblem := range needProblemsInds {
				if !participated || problems[needProblem].Score == 0 {
					problemsFromContest.Problems = append(problemsFromContest.Problems,
						needProblems.Problems[contest.Title][indInNeedProblems])
				}
			}
			result[userID].unsolved = append(result[userID].unsolved, problemsFromContest)
			result[userID].total += len(problemsFromContest.Problems)
		}
	}
	for ind, user := range data.Users {
		cur := result[strconv.Itoa(user.Id)]

		// name parse
		// why not just strings.Title()? Just because. https://pkg.go.dev/strings#Title
		fullName := strings.Split(user.Name, " ")
		firstName := cases.Title(language.Russian).String(fullName[1])
		secondName := cases.Title(language.Russian).String(fullName[0])

		usersValues = append(usersValues,
			&UserValues{
				UserID:     user.Id,
				FirstName:  firstName,
				SecondName: secondName,
				FullName:   fmt.Sprintf("[%v] %v %v", user.GroupShort, secondName, firstName),
				Values:     []*Value{},
			},
		)

		unsolvedColor := config.GetColorByCount(cur.total)
		usersValues[ind].Values = append(usersValues[ind].Values,
			&Value{
				Value: strconv.Itoa(cur.total),
				Color: unsolvedColor,
			},
		)

		for _, problemsFromContest := range cur.unsolved {
			var valueColor string
			specialValueColor := ""
			requiredProblemsFromContest := ProblemsFromContest{
				ContestTitle: problemsFromContest.ContestTitle,
				Problems:     make([]string, 0),
			}
			notRequiredProblemsFromContest := ProblemsFromContest{
				ContestTitle: problemsFromContest.ContestTitle,
				Problems:     make([]string, 0),
			}
			for _, problem := range problemsFromContest.Problems {
				if slices.Contains(needProblems.RequiredProblems[problemsFromContest.ContestTitle], problem) {
					requiredProblemsFromContest.Problems = append(requiredProblemsFromContest.Problems, problem)
				} else {
					notRequiredProblemsFromContest.Problems = append(notRequiredProblemsFromContest.Problems, problem)
				}
			}

			requiredProblemsInString := strings.Join(requiredProblemsFromContest.Problems, ", ")
			notRequiredProblemsInString := strings.Join(notRequiredProblemsFromContest.Problems, ", ")
			if requiredProblemsInString == "" && notRequiredProblemsInString == "" {
				notRequiredProblemsInString = config.FullSolveText
				valueColor = config.UnsolvedBorders[0].Color
			} else {
				valueColor = config.UnsolvedBorders[len(config.UnsolvedBorders)-1].Color
				if requiredProblemsInString != "" && notRequiredProblemsInString != "" {
					notRequiredProblemsInString += ", "
				}
				specialValueColor = "#FF0000"
			}
			usersValues[ind].Values = append(usersValues[ind].Values,
				&Value{
					Value:        notRequiredProblemsInString,
					Color:        valueColor,
					SpecialValue: requiredProblemsInString,
					SpecialColor: specialValueColor,
				},
			)
		}
		usersValues[ind].MinimumRemaining = max(0, config.MinimumSolved-cur.solved)
		usersValues[ind].DeadlineRemaining = cur.total
		usersValues[ind].RemainingColor = config.GetColorByCount(max(usersValues[ind].MinimumRemaining, cur.total))
		usersValues[ind].StatusText = config.NotSolvedText
		if usersValues[ind].MinimumRemaining == 0 && cur.total == 0 {
			usersValues[ind].StatusText = config.FullSolveText
		}
	}

	slices.SortFunc(usersValues, func(a, b *UserValues) int {
		return strings.Compare(a.FullName, b.FullName)
	})

	return criterionTitles, usersValues, nil
}
