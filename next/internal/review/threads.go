package review

import (
	"cmp"
	"slices"
)

// Turn is one thing said in a thread: what a person wrote in Comment or, when Answer is set, what was answered to it.
type Turn struct {
	Comment Comment
	Answer  bool
}

// Threads parts comments by the first one each goes back to through Reply, in the order those were made. The turns of
// each stand in the order they were said.
func Threads(all []Comment) [][]Turn {
	of, out := map[int]int{}, [][]Turn{} // of holds the thread of each comment, by its number
	for _, m := range all {
		i, known := of[m.Reply]
		if m.Reply == 0 || !known {
			i = len(out)
			out = append(out, nil)
		}
		of[m.ID] = i
		out[i] = append(out[i], Turn{m, false})
		if m.Result != "" {
			out[i] = append(out[i], Turn{m, true})
		}
	}
	for _, turns := range out {
		slices.SortStableFunc(turns, func(a, b Turn) int {
			if by := cmp.Compare(a.at(), b.at()); by != 0 || a.Answer == b.Answer {
				return by
			}
			if a.Answer { // the comment numbered at was there when the answer was given
				return 1
			}
			return -1
		})
	}
	return out
}

// at is the number of the last comment sent when the turn was said. Comments are numbered in the order they are sent.
func (t Turn) at() int {
	if t.Answer {
		return max(t.Comment.ID, t.Comment.After)
	}
	return t.Comment.ID
}

// Open are the comments of a thread asked back on with nothing sent in it since.
func Open(thread []Turn) []Comment {
	var out []Comment
	for _, t := range slices.Backward(thread) {
		if !t.Answer && t.Comment.Sent {
			break
		}
		if t.Answer && t.Comment.Result == "asked" {
			out = append(out, t.Comment)
		}
	}
	return out
}
