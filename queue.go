package main

import "slices"

// can put this in settings
const STEP_DELTA_ONE = 1

// kind like ctrl+d
const STEP_DELTA_X = 5

type Queue struct {
	tracks []Track
	pos    int // damn you len() why arent you usize
}

func (q *Queue) Load(tracks []Track) {
	q.tracks = slices.Clone(tracks)
	q.pos = 0
}

func (q *Queue) Current() (Track, bool) {
	if q.pos < 0 || q.pos >= len(q.tracks) {
		return Track{}, false
	}
	return q.tracks[q.pos], true
}

func (q *Queue) Play(i int) {
	if i >= 0 && i < len(q.tracks) {
		q.pos = i
	}
}

func (q *Queue) Step(x int) {
	pos := q.pos + x
	if pos >= 0 && pos < len(q.tracks) {
		q.Play(pos)
		return
	}
	// if its out of bounds we just go to last. this is for dyanmic step count
	q.Play(len(q.tracks) - 1)
}
