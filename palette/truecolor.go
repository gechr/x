package palette

// TrueColorDark returns the 24-bit palette tuned for dark backgrounds. Every
// color clears 4.5:1 contrast against #1e1e1e and sits at least 0.10 CIEDE2000
// from every other, and colors are ordered so that consecutive entries stay
// distinct from one another as well. Each call returns a fresh palette the
// caller owns.
func TrueColorDark() Palette {
	return hexColors(
		"#00ccff",
		"#ff3366",
		"#66ff66",
		"#ffcc00",
		"#ff75ff",
		"#ffa500",
		"#24b418",
		"#f0f090",
		"#c0a8fc",
		"#009cf0",
		"#a8c000",
		"#6c84fc",
		"#54d89c",
		"#a86cd8",
		"#ff6699",
		"#3dffec",
		"#fc9c78",
		"#37956f",
	)
}

// TrueColorLight returns the 24-bit palette tuned for light backgrounds. Every
// color clears 4.5:1 contrast against #fafafa and sits at least 0.13 CIEDE2000
// from every other, and colors are ordered so that the most distinct come first.
func TrueColorLight() Palette {
	return hexColors(
		"#3c500a",
		"#be00d2",
		"#dc0a14",
		"#006e96",
		"#a05a00",
		"#00786e",
		"#8c0028",
		"#781464",
		"#d2146e",
		"#5000be",
		"#465afa",
		"#786e00",
		"#1e468c",
		"#78320a",
		"#5a4614",
		"#005032",
		"#50780a",
		"#1e7846",
	)
}
