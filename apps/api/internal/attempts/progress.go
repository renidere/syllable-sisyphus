package attempts

import "context"

// Counts is the per-day progress tally: how many of a user's attempts landed in
// each manual-verdict bucket. It is deliberately counts-only — never a ratio or a
// precise percentage (see docs/scoring.md).
type Counts struct {
	Day     string `json:"day"`
	Clear   int    `json:"clear"`
	Weak    int    `json:"weak"`
	Repeat  int    `json:"repeat"`
	Unrated int    `json:"unrated"`
	Total   int    `json:"total"`
}

// ProgressForDay tallies a user's attempts for the given calendar day by rating,
// with an empty rating counted as Unrated. Total is the attempt count. An empty
// day defaults to today (UTC). Invalid days surface ErrInvalidDay.
func (s *Service) ProgressForDay(ctx context.Context, userID, day string) (Counts, error) {
	items, err := s.ListByDay(ctx, userID, day)
	if err != nil {
		return Counts{}, err
	}
	counts := Counts{Day: day, Total: len(items)}
	for _, a := range items {
		switch a.Rating {
		case "clear":
			counts.Clear++
		case "weak":
			counts.Weak++
		case "repeat":
			counts.Repeat++
		default:
			counts.Unrated++
		}
	}
	return counts, nil
}
