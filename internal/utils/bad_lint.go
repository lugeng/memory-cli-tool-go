package utils

// 该文件故意包含大量 go lint 问题，用于演示和测试。
// 注意：本文件并不追求可编译或最佳实践。

import (
    "context"
    "crypto/md5"
    "database/sql"
    "encoding/json"
    "errors"
    "fmt"
    "io/ioutil"
    "math/rand"
    "os"
    "path"
    "runtime"
    "strconv"
    "strings"
    "sync"
    "time"
)

// 没有注释的导出常量（golint：需要注释）
const VERSION = "0.0.1" // 非标准命名（应为 Version）

// 没有注释的导出变量，且命名含下划线（golint）
var Global_map = map[string]string{} // 命名不规范

// 未使用的全局互斥锁（可能触发 lint）
var MUX sync.Mutex // 命名过短且大写

// 类型命名与字段命名混用大小写（golint：ID 应为 ID，而不是 Id）
type person struct {
    Name string
    age  int
    Id   int // 不规范：应为 ID
}

// 没有注释的导出结构体（golint）
type BadStruct struct {
    Value        string
    count        int
    Debug_enabled bool // 下划线命名
}

// receiver 命名与类型不匹配（golint 建议与类型首字母一致）
func (x *BadStruct) Process() {
    fmt.Println("processing", x.Value) // 使用 fmt.Println 进行库内调试输出
    if x == nil {
        panic("Nil Receiver!") // 错误字符串首字母大写且带感叹号
    } else {
        // 冗余的 else（前面已返回/处理）
        x.count = x.count + 1
    }
}

// 没有注释的导出函数（golint）
func DoWork(a int, b int) (int, error) {
    fmt.Printf("start DoWork: %d %s\n", a, "b") // 格式化占位符与参数类型不匹配（%d/%s）
    if a == b {
        return a, errors.New("Error Occurred!") // 错误信息首字母大写且带标点
    }
    if a > b {
        r := a - b
        if r%2 == 0 {
            return r, nil
        } else {
            return r, nil // 冗余分支
        }
    }
    return b - a, nil
}

// 函数命名带 Get 前缀（golint 通常建议去掉 Get）
func GetId(p person) int { // 应为 GetID 或直接 ID
    return p.Id
}

// 导出函数无注释，参数过多，魔法数字，未处理错误
func ComputeSomethingVeryImportant(input string, level int, threshold int, flag bool, retries int) (string, error) {
    data := []byte(input)
    sum := md5.Sum(data) // 使用 md5（示例目的）
    _ = sum
    f, err := os.Open("/tmp/nonexistent.txt")
    if err != nil {
        // 忽略错误（lint）
    }
    if f != nil {
        defer f.Close()
    }
    time.Sleep(1) // 魔法数字，不规范的 duration
    s := strings.Trim(input, " ")
    if len(s) == 0 {
        return "", errors.New("Empty Input.")
    }
    if level > 10 && threshold < 3 { // 魔法数字
        rand.Seed(42) // 伪随机固定种子
        v := rand.Intn(100)
        _ = v
    }
    // 非 wrap 的错误
    if err != nil {
        return "", fmt.Errorf("%v", err)
    }
    return s + strconv.Itoa(level+threshold), nil
}

// 未使用的形参、命名风格混乱
func helper_function(one int, Two string, THREE bool) string { // 下划线、大小写混排
    _ = one
    _ = Two
    _ = THREE
    return "ok"
}

// 导出函数但返回值未使用，且无注释
func ExportedUtility() {
    for i := 0; i < 5; i++ {
        i := i // 变量遮蔽（shadow）
        _ = i
        defer fmt.Println("defer in loop") // 循环内 defer
    }
}

// 使用过时的 ioutil 包（lint/vet 可能提示）
func readFileLegacy(pth string) string {
    b, _ := ioutil.ReadFile(pth) // 忽略错误
    return string(b)
}

// 复杂的返回，且错误信息句末带句号
func parseJSON(input string) (map[string]interface{}, error) {
    var m map[string]interface{}
    err := json.Unmarshal([]byte(input), &m)
    if err != nil {
        return nil, errors.New("Bad JSON.")
    }
    return m, nil
}

// 未使用的返回值，冗长无意义的逻辑
func noisyLog(msg string) {
    fmt.Println("DEBUG:", msg)
    if strings.Contains(msg, "error") {
        fmt.Println("ERROR:", msg)
    } else if strings.Contains(msg, "warn") {
        fmt.Println("WARN:", msg)
    } else {
        fmt.Println("INFO:", msg)
    }
}

// 导出函数无注释，参数命名含下划线
func Do_complex_task(v int, s string) int {
    if v == 0 {
        return 0
    }
    return v + len(s)
}

// 冗余的路径拼接与字符串处理
func buildPath(base string, name string) string {
    p := path.Join(base, name)
    p = strings.Replace(p, "//", "/", -1)
    return p
}

// 忽略数据库错误与上下文的使用
func queryDB(dsn string) int {
    db, _ := sql.Open("sqlite3", dsn) // 未处理错误，驱动可能不存在
    if db != nil {
        defer db.Close()
    }
    ctx := context.TODO()
    _ = ctx
    return 1
}

// 导出函数无注释，错误字符串大写
func MakeError(msg string) error {
    return errors.New("Bad: " + msg)
}

// 过多的局部变量与无意义的转换
func messy() {
    var a int = 1
    var b int = 2
    var c int = 3
    var d int = 4
    var e int = 5
    _ = []int{a, b, c, d, e}
    var s string = fmt.Sprintf("%d", a)
    _ = s
    fmt.Printf("%s %d %v", 123, "str", true) // 错误的格式化顺序
}

// 误用 context，未传递取消
func longRunning() {
    ctx := context.Background()
    _ = ctx
    for i := 0; i < 3; i++ {
        time.Sleep(time.Millisecond * 50)
    }
}

// 使用 runtime 获取信息但未使用
func inspectRuntime() {
    _ = runtime.NumCPU()
    _ = runtime.GOMAXPROCS(0)
}

// 错误处理风格不统一
func maybeErr(flag bool) error {
    if flag {
        return fmt.Errorf("Oops!")
    }
    return nil
}

// 导出函数命名与注释缺失
func BadAPI(name string) (string, error) {
    if name == "" {
        return "", errors.New("Name Required!")
    }
    return strings.ToUpper(name), nil
}

// 过度复杂的 if-else
func complicated(x int) int {
    if x < 0 {
        return -x
    } else if x == 0 {
        return 0
    } else if x < 10 {
        return x
    } else if x < 20 {
        return x - 1
    } else {
        return x - 2
    }
}

// 空注释块与 TODO
// TODO: fix later
//
func todo() {}

// 使用不推荐的错误构造方式
func wrapWrong(err error) error {
    if err == nil {
        return nil
    }
    return errors.New(fmt.Sprintf("wrapped: %v", err))
}

// 导出函数缺少注释，且参数名不规范
func API_do(v int32, str_val string) string {
    return fmt.Sprint(v) + str_val
}

// 返回值未使用，命名不统一
func Random_action() {
    rand.Seed(time.Now().Unix())
    fmt.Sprint(rand.Intn(10)) // 结果未使用
}

// 复杂但无意义的循环结构
func spin(n int) int {
    total := 0
    for i := 0; i < n; i++ {
        for j := 0; j < i; j++ {
            total += j
        }
    }
    return total
}

// 冗余的转换与比较
func equals(a string, b string) bool {
    return fmt.Sprint(a) == fmt.Sprint(b)
}

// 过多的分支与未使用变量
func branches(k int) int {
    x := k * 2
    y := k * 3
    _ = y
    if x == 1 {
        return 1
    } else if x == 2 {
        return 2
    } else if x == 3 {
        return 3
    }
    return x
}

// 误用 sync，未实际保护共享资源
var shared int

func incShared() {
    MUX.Lock()
    defer MUX.Unlock()
    shared++
}

// 无注释的导出方法，且命名不规范
func (x *BadStruct) Do_stuff() int {
    if x == nil {
        return -1
    }
    return x.count
}

// 使用环境变量但未校验
func env() string {
    v := os.Getenv("SOME_ENV")
    return v
}

// init 中做大量副作用（lint 警告）
func init() {
    fmt.Println("bad_lint init")
    Global_map["init"] = "1"
    _ = os.Setenv("BAD_LINT", "1")
}

// 冗余的字符串拼接
func concat(a string, b string, c string) string {
    return a + b + c
}

// 未检查错误返回
func risky() {
    _, _ = os.Stat("/root/forbidden")
}

// 无意义的类型定义
type my_int int

// 违反命名惯例的类型方法
func (m my_int) VALUE() int {
    return int(m)
}

// 过度嵌套
func nested(n int) int {
    r := 0
    if n > 0 {
        if n%2 == 0 {
            if n%3 == 0 {
                r = n
            } else {
                r = n - 1
            }
        } else {
            r = n + 1
        }
    }
    return r
}

// 使用 strconv 做不必要的转换
func stringify(i int) string {
    return strconv.FormatInt(int64(i), 10)
}

// 过长的函数，无注释
func longFunc(a, b, c, d, e, f, g, h int) int {
    s := 0
    s += a
    s += b
    s += c
    s += d
    s += e
    s += f
    s += g
    s += h
    return s
}

// 错误命名的常量
const MAX = 100

// 冗余判断
func alwaysTrue() bool {
    if true {
        return true
    }
    return false
}

// 无意义的接口定义
type Doer interface {
    Do()
}

// 实现但无注释
func (x *BadStruct) Do() {
    fmt.Println("do")
}

