// Author: Lutong.li
package repository

import (
	"context"
	"reflect"
	"testing"

	"github.com/AlexLi-Dev/webook/internal/domain"
	"github.com/AlexLi-Dev/webook/internal/repository/cache"
	"github.com/AlexLi-Dev/webook/internal/repository/dao"
)

func TestUserRepositoryv1_FindById(t *testing.T) {
	type fields struct {
		dao   dao.UserDAO
		cache cache.UserCache
	}
	type args struct {
		ctx    context.Context
		userid int64
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    domain.User
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &UserRepositoryv1{
				dao:   tt.fields.dao,
				cache: tt.fields.cache,
			}
			got, err := r.FindById(tt.args.ctx, tt.args.userid)
			if (err != nil) != tt.wantErr {
				t.Errorf("FindById() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FindById() got = %v, want %v", got, tt.want)
			}
		})
	}
}
