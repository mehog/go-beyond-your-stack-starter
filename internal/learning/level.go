package learning

import "fmt"

type Level int

const (
	LevelNone     Level = 0
	LevelLearning Level = 1
	LevelWorking  Level = 2
	LevelStrong   Level = 3
)

func ParseLevel(s string) (Level, error) {
	switch s {
	case "none":
		return LevelNone, nil
	case "learning":
		return LevelLearning, nil
	case "working":
		return LevelWorking, nil
	case "strong":
		return LevelStrong, nil
	default:
		return 0, fmt.Errorf("unknown level %q", s)
	}
}

func (l Level) String() string {
	switch l {
	case LevelNone:
		return "none"
	case LevelLearning:
		return "learning"
	case LevelWorking:
		return "working"
	case LevelStrong:
		return "strong"
	default:
		return fmt.Sprintf("level(%d)", int(l))
	}
}

func (l Level) Label() string {
	switch l {
	case LevelNone:
		return "None"
	case LevelLearning:
		return "Learning"
	case LevelWorking:
		return "Working"
	case LevelStrong:
		return "Strong"
	default:
		return l.String()
	}
}

// MinutesToCloseGap estimates study time from current to target (2h / 6h / 10h per level step).
func MinutesToCloseGap(current, target Level) int {
	if current >= target {
		return 0
	}
	total := 0
	for lv := current + 1; lv <= target; lv++ {
		switch lv {
		case LevelLearning:
			total += 120
		case LevelWorking:
			total += 360
		case LevelStrong:
			total += 600
		}
	}
	return total
}
