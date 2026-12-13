package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// 版本信息
const Version = "v2026.12.13"
const Author = "ymc-github <yemiancheng1993@163.com> (https://github.com/ymc-github)"

const (
	repositoriesFile = "/etc/apk/repositories"
	backupFile       = "/etc/apk/repositories.backup"
	alpineRelease    = "/etc/alpine-release"
)

var usage = `Alpine apk 镜像源切换工具

概要
  {bin} 用于查看、切换、恢复 Alpine 的 apk 镜像源，
  支持预设源与自定义源，并在切换后执行 apk update。

用法
  {bin} --cmd <命令> [选项]
  {bin} help <命令>

命令
  repo/list             列出支持的预设镜像源
  repo/current          显示当前的镜像源
  repo/use              使用预设镜像源（--name）
  repo/set              使用自定义镜像源（--url）
  repo/restore          从备份恢复默认源

共用参数
  -c, --cmd                   要执行的命令               (默认: repo/list)
      --name <name>           预设源名（repo/use 用）
                              可选: aliyun qinghua ustc huawei tencent alpine
      --url <url>             自定义源地址（repo/set 用，可多行）
      --dry-run               仅预览，不执行/不落盘
  -h, --help                  显示帮助
  -v, --version               显示版本
      --author                显示作者

示例
  # 列出预设源
  {bin} --cmd repo/list

  # 查看当前源
  {bin} --cmd repo/current

  # 使用清华源
  {bin} --cmd repo/use --name qinghua

  # 使用自定义源（先预览）
  {bin} --cmd repo/set --url "https://example.com/alpine/v3.20/main" --dry-run
  {bin} --cmd repo/set --url "https://example.com/alpine/v3.20/main"

  # 恢复默认源
  {bin} --cmd repo/restore

更多帮助
  {bin} help <命令>
  例如: {bin} help repo/use
`

var cmdUsages = map[string]string{
	"repo/list": `用法: {bin} --cmd repo/list

功能：列出支持的预设镜像源名称。
  aliyun qinghua ustc huawei tencent alpine

示例：
  {bin} --cmd repo/list
`,

	"repo/current": `用法: {bin} --cmd repo/current

功能：显示当前 /etc/apk/repositories 内容。

示例：
  {bin} --cmd repo/current
`,

	"repo/use": `用法: {bin} --cmd repo/use --name <name> [--dry-run]

功能：切换到预设镜像源，切换前自动备份到 /etc/apk/repositories.backup，
切换后执行 apk update。
  预设源: aliyun qinghua ustc huawei tencent alpine

适用参数：
  --name <name>           预设源名（必填）
  --dry-run               仅预览，不落盘、不执行 apk update

示例：
  {bin} --cmd repo/use --name qinghua
  {bin} --cmd repo/use --name aliyun --dry-run
`,

	"repo/set": `用法: {bin} --cmd repo/set --url <url> [--dry-run]

功能：切换为自定义镜像源（可多行，用换行分隔），切换前自动备份，
切换后执行 apk update。

适用参数：
  --url <url>             自定义源地址（必填，可多行）
  --dry-run               仅预览，不落盘、不执行 apk update

示例：
  {bin} --cmd repo/set --url "https://example.com/alpine/v3.20/main"
  {bin} --cmd repo/set --url "https://example.com/alpine/v3.20/main
https://example.com/alpine/v3.20/community" --dry-run
`,

	"repo/restore": `用法: {bin} --cmd repo/restore [--dry-run]

功能：从 /etc/apk/repositories.backup 恢复默认源；
若备份不存在，则回退为官方源。恢复后执行 apk update。

适用参数：
  --dry-run               仅预览，不落盘、不执行 apk update

示例：
  {bin} --cmd repo/restore
  {bin} --cmd repo/restore --dry-run
`,
}

// binName 返回当前可执行文件名（去掉 .exe 后缀）
func binName() string {
	name := filepath.Base(os.Args[0])
	name = strings.TrimSuffix(name, ".exe")
	name = strings.TrimSuffix(name, ".EXE")
	if name == "" || name == "." || name == string(filepath.Separator) {
		return "iurx"
	}
	return name
}

func renderHelp(text string) string {
	return strings.ReplaceAll(text, "{bin}", binName())
}

func printCmdHelp(cmd string) {
	if cmd == "" {
		fmt.Fprintf(os.Stderr, renderHelp(usage))
		return
	}
	if text, ok := cmdUsages[cmd]; ok {
		fmt.Fprintf(os.Stderr, renderHelp(text))
		return
	}
	fmt.Fprintf(os.Stderr, "未知命令: %s\n\n", cmd)
	fmt.Fprintf(os.Stderr, renderHelp(usage))
}

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "help" {
		if len(os.Args) >= 3 {
			printCmdHelp(os.Args[2])
		} else {
			printCmdHelp("")
		}
		return
	}

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, renderHelp(usage))
	}

	var (
		cmd     string
		name    string
		url     string
		dryRun  bool
		help    bool
		version bool
		author  bool
	)

	flag.StringVar(&cmd, "c", "repo/list", "")
	flag.StringVar(&cmd, "cmd", "repo/list", "")
	flag.StringVar(&name, "name", "", "")
	flag.StringVar(&url, "url", "", "")
	flag.BoolVar(&dryRun, "dry-run", false, "")
	flag.BoolVar(&help, "h", false, "")
	flag.BoolVar(&help, "help", false, "")
	flag.BoolVar(&version, "v", false, "")
	flag.BoolVar(&version, "version", false, "")
	flag.BoolVar(&author, "author", false, "")

	flag.Parse()

	if help || len(os.Args) == 1 {
		flag.Usage()
		return
	}
	if version {
		fmt.Println(Version)
		return
	}
	if author {
		fmt.Println(Author)
		return
	}

	runCommand(cmd, dryRun, name, url)
}

func runCommand(cmd string, dryRun bool, name, url string) {
	switch cmd {

	case "repo/list":
		fmt.Println("支持的镜像源:")
		fmt.Println("  aliyun qinghua ustc huawei tencent alpine")

	case "repo/current":
		b, err := os.ReadFile(repositoriesFile)
		if err != nil {
			fmt.Printf("读取 %s 失败: %v\n", repositoriesFile, err)
			return
		}
		fmt.Println("当前的镜像源:")
		fmt.Print(decodeOutput(b))

	case "repo/use":
		if name == "" {
			fmt.Fprintf(os.Stderr, "错误: repo/use 需要 --name\n\n")
			printCmdHelp("repo/use")
			os.Exit(1)
		}
		repo, ok := getRepo(name)
		if !ok {
			fmt.Fprintf(os.Stderr, "错误: 未知的预设源: %s\n\n", name)
			printCmdHelp("repo/use")
			os.Exit(1)
		}
		setApkRepo(dryRun, repo)

	case "repo/set":
		if url == "" {
			fmt.Fprintf(os.Stderr, "错误: repo/set 需要 --url\n\n")
			printCmdHelp("repo/set")
			os.Exit(1)
		}
		setApkRepo(dryRun, url)

	case "repo/restore":
		restoreDefault(dryRun)

	default:
		fmt.Printf("未知命令: %s\n\n", cmd)
		fmt.Fprintf(os.Stderr, renderHelp(usage))
	}
}

// ---------- 预设源 ----------

// alpineVer 读取 /etc/alpine-release 的前两段，如 "3.20"
func alpineVer() string {
	b, err := os.ReadFile(alpineRelease)
	if err != nil {
		return "3.20" // 兜底
	}
	v := strings.TrimSpace(decodeOutput(b))
	parts := strings.Split(v, ".")
	if len(parts) >= 2 {
		return parts[0] + "." + parts[1]
	}
	return v
}

// getRepo 返回预设源内容（多行），未知返回 false
func getRepo(name string) (string, bool) {
	v := alpineVer()
	mk := func(host string) string {
		return fmt.Sprintf("https://%s/alpine/v%s/main\nhttps://%s/alpine/v%s/community", host, v, host, v)
	}
	switch name {
	case "aliyun":
		return mk("mirrors.aliyun.com"), true
	case "qinghua":
		return mk("mirrors.tuna.tsinghua.edu.cn"), true
	case "ustc":
		return mk("mirrors.ustc.edu.cn"), true
	case "huawei":
		return mk("repo.huaweicloud.com"), true
	case "tencent":
		return mk("mirrors.cloud.tencent.com"), true
	case "alpine":
		return mk("dl-cdn.alpinelinux.org"), true
	}
	return "", false
}

// ---------- 写入与恢复 ----------

// ensureBackup 在备份不存在时备份当前 repositories
func ensureBackup(dryRun bool) {
	if dryRun {
		fmt.Printf("$ test -f %s || cp %s %s\n", backupFile, repositoriesFile, backupFile)
		return
	}
	if _, err := os.Stat(backupFile); err == nil {
		return
	}
	b, err := os.ReadFile(repositoriesFile)
	if err != nil {
		fmt.Printf("备份失败（读取源文件）: %v\n", err)
		return
	}
	if err := os.WriteFile(backupFile, b, 0644); err != nil {
		fmt.Printf("备份失败（写入备份）: %v\n", err)
	}
}

func setApkRepo(dryRun bool, repoURL string) {
	if repoURL == "" {
		fmt.Println("错误：请提供源地址")
		return
	}

	ensureBackup(dryRun)

	fmt.Printf("目标文件: %s\n", repositoriesFile)
	fmt.Println("写入内容:")
	fmt.Println(strings.TrimRight(repoURL, "\n"))
	if dryRun {
		fmt.Println("(dry-run，未写入)")
		fmt.Println("(dry-run，未执行 apk update)")
		return
	}

	content := repoURL
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	if err := os.WriteFile(repositoriesFile, []byte(content), 0644); err != nil {
		fmt.Printf("写入 %s 失败: %v\n", repositoriesFile, err)
		return
	}
	fmt.Println("镜像源已切换")

	runExternal(false, "apk", "update")
}

func restoreDefault(dryRun bool) {
	var content string
	if _, err := os.Stat(backupFile); err == nil {
		b, err := os.ReadFile(backupFile)
		if err != nil {
			fmt.Printf("读取备份失败: %v\n", err)
			return
		}
		content = string(b)
		fmt.Println("将从此备份恢复:", backupFile)
	} else {
		v := alpineVer()
		content = fmt.Sprintf("https://dl-cdn.alpinelinux.org/alpine/v%s/main\nhttps://dl-cdn.alpinelinux.org/alpine/v%s/community\n", v, v)
		fmt.Println("警告：未找到备份文件，使用官方源")
	}

	fmt.Printf("目标文件: %s\n", repositoriesFile)
	fmt.Println("写入内容:")
	fmt.Print(content)
	if dryRun {
		fmt.Println("(dry-run，未写入)")
		fmt.Println("(dry-run，未执行 apk update)")
		return
	}

	if err := os.WriteFile(repositoriesFile, []byte(content), 0644); err != nil {
		fmt.Printf("写入 %s 失败: %v\n", repositoriesFile, err)
		return
	}
	fmt.Println("已恢复默认源")

	runExternal(false, "apk", "update")
}

// ---------- 通用执行与解码 ----------

// decodeOutput 把外部命令输出转成 UTF-8。
// 兼容：UTF-16LE/BE(带或不带 BOM)、UTF-8(带或不带 BOM)。
func decodeOutput(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
		return decodeUTF16(b[2:], false)
	}
	if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
		return decodeUTF16(b[2:], true)
	}
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		return string(b[3:])
	}
	limit := len(b)
	if limit > 200 {
		limit = 200
	}
	zeros := 0
	for i := 0; i < limit; i++ {
		if b[i] == 0 {
			zeros++
		}
	}
	if limit >= 4 && zeros*100/limit > 25 {
		return decodeUTF16(b, false)
	}
	if utf8.Valid(b) {
		return string(b)
	}
	return string(b)
}

func decodeUTF16(b []byte, bigEndian bool) string {
	n := len(b) / 2
	u16 := make([]uint16, 0, n)
	for i := 0; i < n; i++ {
		if bigEndian {
			u16 = append(u16, uint16(b[2*i])<<8|uint16(b[2*i+1]))
		} else {
			u16 = append(u16, uint16(b[2*i])|uint16(b[2*i+1])<<8)
		}
	}
	return string(utf16.Decode(u16))
}

// runExternal 执行外部命令；dryRun 时只打印
func runExternal(dryRun bool, name string, args ...string) {
	fmt.Printf("$ %s %s\n", name, strings.Join(args, " "))
	if dryRun {
		fmt.Println("  (dry-run，未执行)")
		return
	}
	c := exec.Command(name, args...)
	c.Env = append(os.Environ(), "WSL_UTF8=1")
	out, err := c.CombinedOutput()
	if len(out) > 0 {
		fmt.Print(decodeOutput(out))
	}
	if err != nil {
		fmt.Printf("执行失败: %v\n", err)
	}
}