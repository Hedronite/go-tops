package m5demoplant

import "context"

// PlantG17 is a deliberate G-17 violation for the M5 G6 CI exit demo.
func PlantG17() context.Context {
	return context.Background()
}
