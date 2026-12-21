package logic

// 会话 Redis key 与会话体定义。仅两类 key，全部落在鉴权中心独占的会话 Redis：
//   authz:sid:{aud}:{sid}         -> 会话体 JSON（TTL=会话有效期），校验只认它存在
//   authz:cur:{aud}:{uid}:{slot}  -> 当前有效 sid 指针（互踢维度：C 端为槽位，可空按 deviceId）
// 全端下线/踢设备通过 SCAN cur 指针完成，不再维护额外索引。
const sessionKeyPrefix = "authz:"

// sessionBody 会话体，存于 authz:sid 主记录。
type sessionBody struct {
	UserID   string `json:"userId"`
	DeviceID string `json:"deviceId"`
	Slot     string `json:"slot"` // 互踢槽位（C 端为设备槽位，空时即 deviceId）
}

func sidKey(aud, sid string) string {
	return sessionKeyPrefix + "sid:" + aud + ":" + sid
}

func curKey(aud, uid, slot string) string {
	return sessionKeyPrefix + "cur:" + aud + ":" + uid + ":" + slot
}
