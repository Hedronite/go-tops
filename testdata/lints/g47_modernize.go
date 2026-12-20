package lints

func g47() {
	var s []int
	_ = s[:len(s):len(s)] // want G-47
}
