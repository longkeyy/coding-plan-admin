package channel

type ProviderType int

const (
	ProviderAliyun    ProviderType = 1
	ProviderByteDance ProviderType = 2
	ProviderBaidu     ProviderType = 3
	ProviderMiniMax   ProviderType = 4
	ProviderZhipu     ProviderType = 5
)

var ProviderNames = map[ProviderType]string{
	ProviderAliyun:    "阿里云 Qwen",
	ProviderByteDance: "字节 Doubao",
	ProviderBaidu:     "百度 ERNIE",
	ProviderMiniMax:   "MiniMax",
	ProviderZhipu:     "智谱 GLM",
}

var ProviderDefaultURLs = map[ProviderType]string{
	ProviderAliyun:    "https://coding.dashscope.aliyuncs.com/v1",
	ProviderByteDance: "https://ark.cn-beijing.volces.com/api/v3",
	ProviderBaidu:     "https://aip.baidubce.com",
	ProviderMiniMax:   "https://api.minimax.io/v1",
	ProviderZhipu:     "https://open.bigmodel.cn/api/paas/v4",
}

func (p ProviderType) Name() string {
	if name, ok := ProviderNames[p]; ok {
		return name
	}
	return "Unknown"
}

func (p ProviderType) DefaultURL() string {
	if url, ok := ProviderDefaultURLs[p]; ok {
		return url
	}
	return ""
}
