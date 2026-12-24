package redis

import (
	"GinChat/models"
	"context"
	"errors"
	"time"

	"github.com/goccy/go-json"
	"github.com/redis/go-redis/v9"
)

const (
	KeyUserOnline      = "user:online:"
	KeyFriendReqUnread = "friend:request:unread:"
	UnreadExpire       = 3 * 24 * time.Hour
	KeyGroupMemberId   = "group:member:"
	KeyFriendList      = "friend:list:"
	UserOffline        = 0
	LockSession        = "lock:session:"
)

func SetUserOnline(ctx context.Context, userId string, status int) error {

	key := KeyUserOnline + userId
	// 先清空旧数据（避免重复）
	Rdb.Del(ctx, key)
	return Rdb.Set(ctx, key, status, 7*24*time.Hour).Err()
}

func GetUserLine(ctx context.Context, userId string) (int, error) {

	key := KeyUserOnline + userId
	val, err := Rdb.Get(ctx, key).Int()
	if errors.Is(err, redis.Nil) {
		//key不存在默认离线
		return UserOffline, nil
	}
	return val, nil
}
func SetFriendReqUnread(ctx context.Context, userId string, count int64) error {

	key := KeyFriendReqUnread + userId
	// 先清空旧数据（避免重复）
	Rdb.Del(ctx, key)
	Rdb.Expire(ctx, key, UnreadExpire)
	return Rdb.Set(ctx, key, count, UnreadExpire).Err()
}
func GetFriendReqUnread(ctx context.Context, userId string) (int64, error) {

	val, err := Rdb.Get(ctx, KeyFriendReqUnread+userId).Int64()
	return val, err
}
func IncrFriendReqUnread(ctx context.Context, userId string) error {
	key := KeyFriendReqUnread + userId
	_, err := Rdb.Incr(ctx, key).Result()
	if err != nil {
		return err
	}
	//续期
	Rdb.Expire(ctx, key, UnreadExpire)
	return nil
}

func SetGroupMemberIds(ctx context.Context, groupId string, memberIds []string) error {
	key := KeyGroupMemberId + groupId
	if len(memberIds) == 0 {
		return nil
	}
	// 先清空旧数据（避免重复）
	Rdb.Del(ctx, key)
	//将memberids全部id转any
	var members []interface{}
	for _, id := range memberIds {
		members = append(members, id)
	}
	Rdb.Expire(ctx, key, 5*24*time.Hour)
	return Rdb.SAdd(ctx, key, members...).Err()
}
func GetGroupMemberIds(ctx context.Context, groupId string) ([]string, error) {
	key := KeyGroupMemberId + groupId
	memberIds, err := Rdb.SMembers(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	//Redis 的 SMembers 行为：
	//key 不存在 → 返回空切片 [] + nil error
	//key 存在但为空 → 返回空切片 [] + nil error
	return memberIds, nil
}

func SaveFriendList(ctx context.Context, userId string, friends []models.FriendResp) error {

	if len(friends) == 0 {
		return nil
	}
	key := KeyFriendList + userId
	// 先清空旧数据（避免重复）
	Rdb.Del(ctx, key)
	pipe := Rdb.Pipeline()
	for _, friend := range friends {
		data, err := json.Marshal(friend)
		if err != nil {
			return err
		}
		pipe.LPush(ctx, key, data)
	}
	pipe.Expire(ctx, key, 3*24*time.Hour)
	_, err := pipe.Exec(ctx)
	return err
}
func GetFriendList(ctx context.Context, userId string) ([]models.FriendResp, error) {

	key := KeyFriendList + userId
	var friends []models.FriendResp
	result, err := Rdb.LRange(ctx, key, 0, -1).Result()
	if err != nil {
		return friends, err
	}
	for _, friend := range result {
		var friendResp models.FriendResp
		err = json.Unmarshal([]byte(friend), &friendResp)
		if err != nil {
			return friends, err
		}
		friends = append(friends, friendResp)
	}
	return friends, nil
}
