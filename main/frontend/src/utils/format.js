// 判题状态与文案，与后端 model 常量保持一致。
export const JUDGE_STATUS = {
  Pending: { text: '等待评测', type: 'info' },
  Judging: { text: '评测中', type: 'warning' },
  Accepted: { text: '答案正确', type: 'success' },
  WrongAnswer: { text: '答案错误', type: 'danger' },
  TimeLimitExceeded: { text: '超出时间限制', type: 'danger' },
  MemoryLimitExceeded: { text: '超出内存限制', type: 'danger' },
  RuntimeError: { text: '运行时错误', type: 'danger' },
  CompileError: { text: '编译错误', type: 'danger' },
  SystemError: { text: '系统错误', type: 'info' },
  OutputLimitExceeded: { text: '输出超限', type: 'danger' }
}

export const statusText = (status) => JUDGE_STATUS[status]?.text || status || '-'

export const statusType = (status) => JUDGE_STATUS[status]?.type || 'info'

// 提交语言，顺序与后端 model.SupportedLanguages 一致
export const LANGUAGES = [
  { key: 'cpp', name: 'C++' },
  { key: 'c', name: 'C' },
  { key: 'python', name: 'Python 3' },
  { key: 'java', name: 'Java' },
  { key: 'go', name: 'Go' },
  { key: 'php', name: 'PHP' }
]

export const languageName = (key) =>
  LANGUAGES.find((item) => item.key === key)?.name || key || '-'

export const DIFFICULTIES = [
  '暂无评定',
  '入门',
  '普及-',
  '普及/提高-',
  '普及+/提高',
  '提高+/省选-',
  '省选/NOI-',
  'NOI/NOI+/CTSC'
]

// 各难度的默认积分，与后端 model.DifficultyPoints 保持一致。
export const DIFFICULTY_POINTS = {
  '暂无评定': 0,
  '入门': 10,
  '普及-': 20,
  '普及/提高-': 30,
  '普及+/提高': 45,
  '提高+/省选-': 60,
  '省选/NOI-': 80,
  'NOI/NOI+/CTSC': 100
}

// 难度配色对标洛谷：暂无评定为灰色，其余为七色阶梯。
export const DIFFICULTY_COLORS = {
  '暂无评定': '#bfbfbf',
  '入门': '#fe4c61',
  '普及-': '#f39c11',
  '普及/提高-': '#ffc116',
  '普及+/提高': '#52c41a',
  '提高+/省选-': '#3498db',
  '省选/NOI-': '#9d3dcf',
  'NOI/NOI+/CTSC': '#0e1d69'
}

// 洛谷算法标签全集，作为题目标签的预设候选项；用户仍可输入自定义标签。
export const ALGORITHM_TAGS = [
  // 基础与暴力
  '模拟', '枚举', '排序', '贪心', '分治', '递推', '递归', '构造', '高精度', '打表', '随机化',
  // 搜索
  'DFS', 'BFS', '双向搜索', '迭代加深', 'A*', 'IDA*', '启发式搜索', '剪枝', '回溯', '记忆化搜索',
  // 二分 / 双指针 / 前缀和
  '二分', '三分', '二分答案', '双指针', '前缀和', '差分', '离散化', '倍增', 'RMQ',
  // 位运算
  '位运算', '二进制', 'bitset', '状态压缩',
  // 动态规划
  '动态规划', '背包', '完全背包', '多重背包', '分组背包', '区间 DP', '树形 DP', '状压 DP', '数位 DP',
  '概率 DP', '期望 DP', '环形 DP', '斜率优化', '单调队列优化', '四边形不等式优化', '矩阵优化',
  '插头 DP', '计数 DP', '状态压缩 DP',
  // 数据结构
  '栈', '队列', '链表', '哈希表', '并查集', '堆', '优先队列', '单调栈', '单调队列', '树状数组',
  '线段树', '可持久化线段树', '主席树', '平衡树', 'Splay', 'Treap', '无旋 Treap', '红黑树', '跳表',
  '分块', '莫队', '树套树', '树链剖分', 'ST 表', 'K-D Tree', 'Link-Cut Tree', '字典树', '可持久化字典树',
  'AC 自动机', '后缀数组', '后缀自动机', '回文自动机', '左偏树', '李超线段树', '笛卡尔树', '珂朵莉树',
  // 图论
  '图论', '最短路', 'Dijkstra', 'SPFA', 'Floyd', '最小生成树', 'Kruskal', 'Prim', '拓扑排序',
  '差分约束', '强连通分量', '双连通分量', '割点', '割边', '桥', '缩点', '点双', '边双', 'LCA',
  '最近公共祖先', '树上差分', '基环树', '虚树', '仙人掌', '网络流', '最大流', '最小割', '费用流',
  '二分图', '二分图匹配', '匈牙利算法', '2-SAT', '欧拉回路', '欧拉路径', '生成树', '矩阵树定理',
  // 数学
  '数学', '数论', '素数', '筛法', '线性筛', '快速幂', '逆元', '欧拉函数', '扩展欧几里得',
  '中国剩余定理', '高斯消元', '组合数学', '排列组合', '容斥原理', '博弈论', '概率论', '期望',
  '线性代数', '矩阵', '矩阵乘法', '多项式', 'FFT', 'NTT', '生成函数', '莫比乌斯反演', '整除分块',
  'Lucas 定理', '卡特兰数', '斯特林数', '原根', 'BSGS', 'Miller-Rabin', 'Pollard-Rho',
  // 字符串
  '字符串', 'KMP', '字符串哈希', 'Manacher', '最小表示法', '扩展 KMP', 'Z 函数',
  // 计算几何
  '计算几何', '凸包', '扫描线', '旋转卡壳', '半平面交', '最近点对',
  // 其他
  '离线算法', '在线算法', '交互题', '爬山算法', '模拟退火'
]

export const difficultyColor = (difficulty) => DIFFICULTY_COLORS[difficulty] || '#86909c'

// defaultPointsOf 返回难度对应的默认积分，难度为空或未知时按中档处理。
export const defaultPointsOf = (difficulty) => DIFFICULTY_POINTS[difficulty] ?? DIFFICULTY_POINTS['普及+/提高']

export const COMPARE_MODES = [
  { value: 'default', label: '忽略行尾空格与末尾空行' },
  { value: 'exact', label: '严格比对' },
  { value: 'float', label: '浮点数误差比对' },
  { value: 'spj', label: 'Special Judge 程序判定' }
]

export const contestStatusText = (status) =>
  ({ pending: '未开始', running: '进行中', ended: '已结束' }[status] || status)

export const contestStatusType = (status) =>
  ({ pending: 'info', running: 'success', ended: 'info' }[status] || 'info')

const pad = (n) => String(n).padStart(2, '0')

export const formatTime = (value) => {
  if (!value) {
    return '-'
  }
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) {
    return '-'
  }
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

export const formatDuration = (ms) => {
  if (ms === null || ms === undefined) {
    return '-'
  }
  if (ms < 1000) {
    return `${ms}ms`
  }
  return `${(ms / 1000).toFixed(2)}s`
}

export const formatMemory = (kb) => {
  if (!kb) {
    return '0KB'
  }
  if (kb < 1024) {
    return `${kb}KB`
  }
  return `${(kb / 1024).toFixed(1)}MB`
}

export const formatFileSize = (bytes) => {
  if (!bytes) {
    return '0B'
  }
  const units = ['B', 'KB', 'MB', 'GB']
  let value = bytes
  let idx = 0
  while (value >= 1024 && idx < units.length - 1) {
    value /= 1024
    idx += 1
  }
  return `${value.toFixed(idx === 0 ? 0 : 1)}${units[idx]}`
}

// toLocalInput 把时间转换为 datetime-local 输入框需要的本地时间字符串。
export const toLocalInput = (value) => {
  if (!value) {
    return ''
  }
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) {
    return ''
  }
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}
