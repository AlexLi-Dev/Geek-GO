// Author: Lutong.li
package time

import (
	"context"
	"math/rand"
	"sort"
	"testing"
)

func randscoreslice() []int {
	scores := make([]int, 200)
	for i := range scores {
		s := int(rand.NormFloat64()*15 + 75) // 均值 75，标准差 15
		if s < 0 {
			s = 0
		}
		if s > 100 {
			s = 100
		}
		scores[i] = s
	}
	//fmt.Println(scores)
	return scores
}

func TestHotPang(t *testing.T) {
	scores := randscoreslice()
	t.Log(scores)
	sort.Ints(scores)
	t.Log(scores)
}

type RankingService interface {
	TopN(ctx context.Context) error
	//TopN(ctx context.Context, n int64) ([]doamin.Article, error)
}

type BatchRankingService struct {
}

func (b *BatchRankingService) TopN(ctx context.Context) error {
	// 小顶堆算法
}
