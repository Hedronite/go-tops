package tc

// int tops_fixture_add(int a, int b) { return a + b; }
import "C" // want "package imports C"

var _ = C.int(1)
