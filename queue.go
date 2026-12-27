package main

import "slices"

// can put this in settings
const STEP_DELTA_ONE = 1

// kind like ctrl+d
const STEP_DELTA_X = 5

type Queue struct {
	songs []Song
	pos   int // damn you len() why arent you usize
}

func (q *Queue) Load(songs []Song) {
	q.songs = slices.Clone(songs)
	q.pos = 0
}

func (q *Queue) Current() (Song, bool) {
	if q.pos < 0 || q.pos >= len(q.songs) {
		return Song{}, false
	}
	return q.songs[q.pos], true
}

func (q *Queue) Play(i int) {
	if i >= 0 && i < len(q.songs) {
		q.pos = i
	}
}

func (q *Queue) Step(x int) {
	// if its out of bounds we just go to last. this is for dyanmic step count
	q.Play(len(q.songs) - 1)
	if len(q.songs) == 0 {
		return
	}
	q.pos = max(0, min(q.pos+x, len(q.songs)-1))
}
