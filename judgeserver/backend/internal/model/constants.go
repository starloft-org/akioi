package model

// 用户角色
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// 用户状态
const (
	UserStatusActive = 1
	UserStatusBanned = 2
)

// 判题状态
const (
	StatusPending             = "Pending"
	StatusJudging             = "Judging"
	StatusAccepted            = "Accepted"
	StatusWrongAnswer         = "WrongAnswer"
	StatusTimeLimitExceeded   = "TimeLimitExceeded"
	StatusMemoryLimitExceeded = "MemoryLimitExceeded"
	StatusRuntimeError        = "RuntimeError"
	StatusCompileError        = "CompileError"
	StatusSystemError         = "SystemError"
	StatusOutputLimitExceeded = "OutputLimitExceeded"
)

// 题目可见性
const (
	ProblemVisibilityPublic = 1
	ProblemVisibilityHidden = 2
)

// 比对模式
const (
	CompareModeDefault = "default"
	CompareModeExact   = "exact"
	CompareModeFloat   = "float"
	// CompareModeSPJ 表示用主站下发的 Special Judge 程序判定每个测试点。
	CompareModeSPJ = "spj"
)

// 提交语言
const (
	LangCpp    = "cpp"
	LangC      = "c"
	LangPython = "python"
	LangJava   = "java"
	LangGo     = "go"
	LangPHP    = "php"
)

// SupportedLanguages 返回开放给用户选择的提交语言，键与评测进程的编译配置一一对应。
func SupportedLanguages() []map[string]string {
	return []map[string]string{
		{"key": LangCpp, "name": "C++"},
		{"key": LangC, "name": "C"},
		{"key": LangPython, "name": "Python 3"},
		{"key": LangJava, "name": "Java"},
		{"key": LangGo, "name": "Go"},
		{"key": LangPHP, "name": "PHP"},
	}
}

// IsSupportedLanguage 判断语言标识是否受支持。
func IsSupportedLanguage(key string) bool {
	for _, item := range SupportedLanguages() {
		if item["key"] == key {
			return true
		}
	}
	return false
}

// 难度
const (
	DifficultyEntry    = "入门"
	DifficultyPopularM = "普及-"
	DifficultyPopular  = "普及"
	DifficultyImprove  = "提高"
	DifficultyProvince = "省选"
	DifficultyNOI      = "NOI"
)

// 比赛状态（按当前时间与起止时间计算）
const (
	ContestStatusPending = "pending"
	ContestStatusRunning = "running"
	ContestStatusEnded   = "ended"
)
