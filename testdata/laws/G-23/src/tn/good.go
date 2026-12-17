package tn

var (
	registry = map[string]int{}
	entries  = []string{}
)

type myAlias int

func init() {
	RegisterHandler("a", 1)
	registerAll()
	registry["k"] = 1
	entries = append(entries, "x")
	_ = make([]string, 0, 4)
	_ = myAlias(1)
}

func RegisterHandler(name string, n int) {
	registry[name] = n
}

func registerAll() {
	entries = append(entries, "all")
}

func init() {
	//tops:ack G-23 loads defaults once at package startup before registration
	loadDefaults()
	_ = loadDefaults() //tops:ack G-23 intentionally warms the cache during init
}

func loadDefaults() int { return 0 }
