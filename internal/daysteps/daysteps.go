package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	slice := strings.Split(datastring, ",")

	if len(slice) != 2 {
		return errors.New("the slice length should be equal to two")
	}

	steps, err := strconv.Atoi(slice[0])

	if err != nil {
		return err
	}

	if steps <= 0 {
		return errors.New("the number of steps cannot be a negative number or zero")
	}

	ds.Steps = steps

	duration, err := time.ParseDuration(slice[1])

	if err != nil {
		return err
	}

	if duration <= 0 {
		return errors.New("the length of a walk cannot be a negative number or zero")
	}

	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}
