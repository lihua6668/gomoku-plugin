package main

import (
 "fmt"
 "sync"
 "time"
)

const gomokuSlowReply = 1200 * time.Millisecond

type gomokuReplyTiming struct {
 start time.Time
 preparation, avatars, badges, board, upload, delivery time.Duration
 boardBytes int64
 boardReused bool
}

func (t *gomokuReplyTiming) log(game chessKind, scope string) {
 elapsed := time.Since(t.start)
 if elapsed < gomokuSlowReply { return }
 // Only fixed labels and measurements; no identities, credentials, payloads or URLs.
 gomoku.log(fmt.Sprintf("game_reply_slow game=%s scope=%s total_ms=%d prepare_ms=%d avatar_ms=%d badge_ms=%d board_ms=%d upload_ms=%d delivery_ms=%d board_bytes=%d board_reused=%t", game.words().create, scope, elapsed.Milliseconds(), t.preparation.Milliseconds(), t.avatars.Milliseconds(), t.badges.Milliseconds(), t.board.Milliseconds(), t.upload.Milliseconds(), t.delivery.Milliseconds(), t.boardBytes, t.boardReused))
}

// Short-lived presentation data only. Cache keys and values never contain a Bee
// callback. Zero values are usable and there is no background janitor.
type gomokuCache[K comparable, V comparable] struct {
 mu sync.Mutex
 entries map[K]gomokuCacheEntry[V]
}

type gomokuCacheEntry[V comparable] struct { value V; expires time.Time }

func (c *gomokuCache[K,V]) get(key K) (value V, ok bool) {
 c.mu.Lock(); defer c.mu.Unlock()
 entry, ok := c.entries[key]
 if !ok { return value, false }
 if !time.Now().Before(entry.expires) { delete(c.entries,key); return value,false }
 return entry.value,true
}

func (c *gomokuCache[K,V]) put(key K, value V, ttl time.Duration, limit int) V {
 now := time.Now()
 c.mu.Lock(); defer c.mu.Unlock()
 if c.entries == nil {c.entries=make(map[K]gomokuCacheEntry[V])}
 var zero V
 if entry,ok:=c.entries[key];ok && value==zero && entry.value!=zero && now.Before(entry.expires) { return entry.value }
 if _,ok:=c.entries[key];!ok && len(c.entries)>=limit {
  var victim K
  var expires time.Time
  for k,e:=range c.entries {if expires.IsZero()||e.expires.Before(expires){victim,expires=k,e.expires}}
  delete(c.entries,victim)
 }
 c.entries[key]=gomokuCacheEntry[V]{value,now.Add(ttl)}
 return value
}

func (c *gomokuCache[K,V]) forget(key K, value V) {
 c.mu.Lock(); defer c.mu.Unlock()
 if entry,ok:=c.entries[key];ok && entry.value==value {delete(c.entries,key)}
}

func (c *gomokuCache[K,V]) reset() {
 c.mu.Lock(); defer c.mu.Unlock()
 c.entries=nil
}

type gomokuAvatarKey struct {robot,user string}
var gomokuAvatars gomokuCache[gomokuAvatarKey,string]

func gomokuCachedAvatar(bee *BeeAPI,robot,id string) string {
 if !gomokuSafeFragment(id) { return "" }
 if robot=="" { return gomokuAvatarURL(bee,id) }
 key:=gomokuAvatarKey{robot,id}
 if url,ok:=gomokuAvatars.get(key);ok{return url}
 url:=gomokuAvatarURL(bee,id)
 ttl:=10*time.Minute
 if url==""{ttl=30*time.Second}
 return gomokuAvatars.put(key,url,ttl,512)
}

// Both the ordinary group route and the contest use this same pipeline.
func gomokuReplyGroup(bee *BeeAPI,key gomokuKey,n gomokuNotice,t *gomokuReplyTiming) {
 phase:=time.Now()
 t.preparation=phase.Sub(t.start)
 defer t.log(n.game,"group")
 gomokuFillAvatars(bee,key.robot,&n)
 t.avatars=time.Since(phase)
 phase=time.Now()
 if n.game==marketChess{marketFillBadges(bee,key.robot,&n)}
 if isPlaneGame(n.game)||n.game==mineChess{gomokuFillSideBadges(bee,key.robot,&n)}
 t.badges=time.Since(phase)
 if n.stage==gomokuWaiting||n.stage==gomokuPlaying||n.stage==gomokuDeploy{gomoku.attachSnapshot(key,n,gomokuPushAuth{},"")}
 n.brand=gomokuTitle()
 if url:=gomokuSendGroupTimed(bee,key,n,t);url!=""&&(n.stage==gomokuPlaying||n.game==drinkChallenge&&n.stage==gomokuWaiting){
  gomoku.attachSnapshot(key,n,gomokuPushAuth{},url)
 }
}
