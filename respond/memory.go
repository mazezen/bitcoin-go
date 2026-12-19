package respond

type MemoryInfoResult struct {
	Locked *LockedObj `json:"locked"`
}

type LockedObj struct {
	Used       int64 `json:"used"`       // 字节(Bytes)
	Free       int64 `json:"free"`       // 字节(Bytes)
	Total      int64 `json:"total"`      // 字节(Bytes)
	Locked     int64 `json:"locked"`     // 字节(Bytes)
	ChunksUsed int64 `json:"chunk_used"` // 块数量
	ChunksFree int64 `json:"chunk_free"` // 块数量
}
