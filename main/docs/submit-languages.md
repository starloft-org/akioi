# 提交语言

目前开放 **C++、C、Python 3、Java、Go、PHP** 六种语言。语言清单由后端 `model.SupportedLanguages()` 统一给出，前端下拉框与后台筛选都取自同一份数据，新增语言只需改这一处加评测端配置。

## 一、各语言的编译与运行方式

| 语言 | 源码文件名 | 编译（或语法检查） | 运行 |
| --- | --- | --- | --- |
| C++ | `main.cpp` | `g++ -std=c++14 -O2 -o /work/main` | `/work/main` |
| C | `main.c` | `gcc -std=c11 -O2 -lm -o /work/main` | `/work/main` |
| Python 3 | `main.py` | `python3 -m py_compile` | `python3 /work/main.py` |
| Java | `Main.java` | `javac -encoding UTF-8 -d /work` | `java -cp /work Main` |
| Go | `main.go` | `go build -o /work/main` | `/work/main` |
| PHP | `main.php` | `php -l` | `php /work/main.php` |

几点约定：

- **Java 的类名必须是 `Main`**，文件名必须是 `Main.java`，否则编译失败。
- Python 与 PHP 先做语法检查，语法错误会显示为「编译错误」，而不是运行时错误。
- Go 的构建缓存放在 `/work` 下（沙箱根文件系统只读），不影响判题结果。
- 编译命令与运行命令都在 `judgeserver/backend/internal/judge/lang.go` 里，可执行文件名支持用环境变量覆盖（见 `judgeserver/.env.example`）。

## 二、时间与内存倍率

解释器与 JVM 有固定启动开销，这部分不该算在选手头上，因此按语言放宽：

| 语言 | 时间倍率 | 内存倍率 | 说明 |
| --- | --- | --- | --- |
| C / C++ / Go | ×1 | ×1 | 编译为原生程序，不额外放宽 |
| Python 3 | ×3 | ×1.5 | 解释执行普遍慢 2–3 倍 |
| Java | ×2 | ×2 | 沙箱内存按 2 倍给，但 `-Xmx` 仍按题目限制设定，堆不会突破题意 |
| PHP | ×2 | ×1.5 | 解释执行 |

举例：题目限制 1000ms / 128MB 时，Python 实际可用 3000ms / 192MB，Java 可用 2000ms / 256MB（堆上限仍是 128MB）。页面上显示的耗时与内存仍是程序真实占用的值。

## 三、沙箱镜像

语言运行环境装在前端无关的判题镜像里（`judgeserver/sandbox/Dockerfile`），基于 `gcc:13`，额外安装 `python3`、`openjdk-17-jdk-headless`、`golang-go`、`php-cli`。

只需要 C/C++ 时可以跳过这些包，镜像会小很多：

```bash
cd judgeserver
docker compose build --build-arg EXTRA_LANGS= sandbox
```

改完镜像必须让判题进程重新拉起容器才会生效：

```bash
docker compose up -d judge
```

## 四、验证

```bash
# 确认镜像里有各语言
for c in python3 java javac go php; do
  docker run --rm --entrypoint sh akioi-sandbox:latest -c "command -v $c || echo MISSING:$c"
done
```

在站点提交同一道题的六份代码（例如 A+B），六种语言都应返回正确结果。若某种语言报「评测环境缺少可执行文件」，说明镜像里没有装对应运行时，或 `PYTHON_BIN` 等变量指向了错误路径。

## 五、新增一门语言要改的地方

1. `main/backend/internal/model/constants.go` 与 `judgeserver/backend/internal/model/constants.go`：加语言常量与 `SupportedLanguages()` 条目。
2. `judgeserver/backend/internal/judge/lang.go`：加编译与运行命令、时间内存倍率。
3. `judgeserver/sandbox/Dockerfile`：装运行时。
4. `main/frontend/src/utils/format.js`：加 `LANGUAGES` 条目（下拉框与筛选）。
5. 如需语法高亮，在 `main/frontend/src/components/CodeEditor.vue` 的 `languageExtension` 里加分支并安装对应 `@codemirror/lang-*`。
