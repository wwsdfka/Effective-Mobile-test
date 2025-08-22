package validation

import (
	"regexp"
	"strconv"

	"github.com/go-playground/validator/v10"
)

func RegisterDateValidation(validate *validator.Validate) {
	validate.RegisterValidation("date_format", func(fl validator.FieldLevel) bool {
		dateStr := fl.Field().String()

		re := regexp.MustCompile(`^\d{2}-\d{4}$`)
		if !re.MatchString(dateStr) {
			return false
		}

		month, err := strconv.Atoi(dateStr[:2])
		if err != nil || month < 1 || month > 12 {
			return false
		}

		year, err := strconv.Atoi(dateStr[3:])
		if err != nil || year < 2000 || year > 2100 {
			return false
		}

		return true
	})
}
