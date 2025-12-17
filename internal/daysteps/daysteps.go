package daysteps

import (
	"fmt"

	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps                 int           // количество шагов
	Duration              time.Duration // длительность прогулки
	personaldata.Personal               //  встроенная структура Personal из пакета

}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// Разбиение строки на части
	parts := strings.Split(datastring, ",")

	// Проверка длины слайса
	if len(parts) != 2 {
		return fmt.Errorf("expected 2 items, received %d", len(parts))
	}

	// Преобразование первого элемента слайса в тип int
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return err
	}
	ds.Steps = steps

	// Проверка на неотрицательность количества шагов
	if ds.Steps <= 0 {
		return fmt.Errorf("the number of steps must be positive")
	}

	// Преобразование второго элемента слайса в time.Duration
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return err
	}
	ds.Duration = duration

	// Проверка на неотрицательность продолжительности
	if ds.Duration <= 0 {
		return fmt.Errorf("the duration should be positive")
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// Вычисляем дистанцию
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)

	// Рассчитываем сожжённые калории
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("error in calculating calories: %w", err)
	}

	// Формируем строку с данными о прогулке
	info := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories)

	return info, nil
}
