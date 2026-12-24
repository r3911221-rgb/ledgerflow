package money

// Amount represents minor currency units (e.g. cents)
type Amount int64

// IsPositive reports whether amount > 0
func (a Amount) IsPositive() bool { return a > 0 }
