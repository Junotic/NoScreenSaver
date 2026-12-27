// Package saver는 화면보호기 창을 띄우고 입력이 들어올 때까지 기다린다.
// 트레이 본체와 다른 프로세스에서 실행되므로 끝나면 메모리가 모두 반환된다.
package saver

import "time"

type Options struct {
	Lunch bool
	Lock  bool // 입력으로 끝날 때 창을 닫기 전에 화면을 잠근다
	Clock func() time.Time
	Limit time.Duration // 0이 아니면 이 시간 뒤 스스로 끝난다 (시험용)
}

const (
	grace  = 800 * time.Millisecond // 실행 직후의 클릭과 가짜 마우스 이동은 무시
	wiggle = 5                      // 이만큼 움직여야 사람이 만진 것으로 본다
)
