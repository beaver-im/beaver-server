package logic

// 会话 Redis key 与会话体定义。仅两类 key，全部落在鉴权中心独占的会话 Redis：
//   authz:sid:{aud}:{sid}  -> 会话体 JSON（TTL=会话有效期），校验只认它存在
//   authz:uid:{aud}:{uid}  -> SET，成员为该用户全部活跃 sid（互踢/踢设备/设备列表都从它出发）
// 不设槽位指针、不做 SCAN：单用户会话数很小，SMEMBERS + 逐条 GET 即是全集。
const sessionKeyPrefix = "authz:"

// sessionBody 会话体，存于 authz:sid 主记录。
type sessionBody struct {
	UserID   string `json:"userId"`
	DeviceID string `json:"deviceId"` // 可选元数据：门户/后台登录无设备标识
	Slot     string `json:"slot"`     // 互踢槽位：同槽位重新登录互踢，不同槽位并存
}

func sidKey(aud, sid string) string {
	return sessionKeyPrefix + "sid:" + aud + ":" + sid
}

func uidKey(aud, uid string) string {
	return sessionKeyPrefix + "uid:" + aud + ":" + uid
}
