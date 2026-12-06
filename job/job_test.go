// Author: Lutong.li
package job

import (
	"fmt"
)

type RankingJob struct {
	name string
}

func (r RankingJob) Name() string {
	return r.name
}

func (r RankingJob) Run() error {
	fmt.Println("job run")
	return nil
}
