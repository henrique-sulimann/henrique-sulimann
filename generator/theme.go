package main

type theme struct {
	name                             string
	ink, muted, line                 string
	faceTop, faceLeft, faceRight     string
	edge                             string
	slabTop, slabLeft, slabRight     string
	accentTop, accentLeft, accentRig string
	mark, bar                        string
}

var themes = []theme{
	{
		name: "dark",
		ink:  "#E6EDF3", muted: "#A3AEBB", line: "#465262",
		faceTop: "#56667A", faceLeft: "#2E3946", faceRight: "#3E4B5B", edge: "#7A8CA1",
		slabTop: "#28313C", slabLeft: "#161C24", slabRight: "#1E2630",
		accentTop: "#FFC53D", accentLeft: "#B98209", accentRig: "#E0A21F",
		mark: "#FFC53D", bar: "#6B7D92",
	},
	{
		name: "light",
		ink:  "#1F2328", muted: "#59636E", line: "#C3CCD6",
		faceTop: "#FFFFFF", faceLeft: "#C3CDD8", faceRight: "#DBE2E9", edge: "#8D9BAA",
		slabTop: "#EEF2F6", slabLeft: "#CBD4DD", slabRight: "#DCE3EA",
		accentTop: "#FFC53D", accentLeft: "#C08500", accentRig: "#E3A417",
		mark: "#B87A00", bar: "#8796A6",
	},
}
