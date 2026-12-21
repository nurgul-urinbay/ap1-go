package loan

const MaxMonths = 12

func ValidatePeriod(month int) (bool, string) {
	if month <= 0 {
		return false, "cant't be negative"
	}
	if month > MaxMonths {
		return false, "can't choose more than 12 month"
	}
	return true, "ok"
}
