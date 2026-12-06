# helpdrift

[English](README.md)

helpdrift 把 README（或其他 Markdown）里写下的子命令和旗标，与 CLI 二进制实际打印的 `--help` 文本做比较。两边不一致时，它输出报告并以非零状态退出，从而让 CI 失败。

它是 CI 门禁。它不改写文档，不生成 man 手册，也不检查链接。

作者：Chengxiang Tang（唐承翔）。许可证：[MIT](LICENSE)。

## 比较什么

指定一个二进制文件，以及一个 Markdown 文件或一个 Markdown 目录。helpdrift 会运行 `<binary> --help`，再对每个直接子命令运行 `<binary> <subcommand> --help`，并报告两类漂移：

- 文档里有，但 help 里没有
- help 里有，但文档里没有

只比较根命令和一层子命令。

## 名称相近的其他项目

这个项目比较的是文档和二进制当场打印的 `--help`。

[github.com/vickhunter/helpdrift](https://github.com/vickhunter/helpdrift) 比较的是文档声明和 pull request 的代码差异。[logsafe](https://github.com/tangchengxiang666/logsafe) 用来给日志脱敏。Lychee 检查链接。它们是不同的工具。

## 构建

```shell
git clone https://github.com/tangchengxiang666/helpdrift.git
cd helpdrift
go build -o helpdrift .
```

模块路径是 `github.com/tangchengxiang666/helpdrift`。这个仓库不发布安装包。

## 用法

```bash
helpdrift --version
helpdrift -v
helpdrift check --binary ./mycli --docs README.md --ignore .helpdriftignore --format json --command-name mycli --timeout 5s
helpdrift check -b ./mycli -d README.md -i .helpdriftignore
./helpdrift check --binary ./mycli --docs ./docs

--help
-h
```

| 旗标 | 所属命令 | 含义 |
| --- | --- | --- |
| `--binary`、`-b` | `check` | 要检查的 CLI 二进制路径。必填。 |
| `--docs`、`-d` | `check` | Markdown 文件，或递归读取 `.md` 与 `.markdown` 的目录。必填。 |
| `--ignore`、`-i` | `check` | 忽略文件。可选。 |
| `--format` | `check` | `text`（默认）或 `json`。 |
| `--command-name` | `check` | 在文档里查找的命令名。默认是二进制文件的基名。 |
| `--timeout` | `check` | 每次 help 调用的超时。默认 `5s`。 |
| `--version`、`-v` | 根命令 | 打印版本号。输出版本行的形式是 helpdrift version 0.1.0。 |
| `--help`、`-h` | 每个命令 | 显示帮助。 |

没有单独的 version 子命令。`--version` 和 `-v` 属于根命令。

## 退出状态

| 状态 | 含义 |
| --- | --- |
| 0 | 没有漂移。 |
| 1 | 有漂移。报告写到 stdout。 |
| 2 | 用法错误或运行错误。消息写到 stderr。 |

## 如何读取文档

helpdrift 不做 Markdown 语法树。它从这些位置记录声明：

- 调用该命令的一行或一段行内代码。命令标记可以是裸名称、`./name`，或基名为该命令的路径。只有紧跟在命令名后面的那个词才算子命令。子命令后面的旗标属于该子命令。如果第一个参数已经是旗标，这一行的旗标属于根命令。
- 用法代码块里的纯旗标行。会扫描的语言是 `bash`、`sh`、`shell`、`console`、`zsh`、`usage`、`text`，以及没有写语言的代码块。空行会清掉当前命令，后面的旗标是“裸旗标”：只要任意一个被检查的命令的 help 里有它，就算文档提到了。
- 内容只有一个旗标的行内代码，例如 `--binary`。它也是裸旗标。

其他语言的代码块会被忽略，因此 README 里可以放 JSON 样例和命令输出。Shell 注释会被忽略。`[command]`、`[flags]` 这类占位符不是子命令。`-abc` 这种粘连的短旗标不会被拆开。`go build -o helpdrift .` 不是 helpdrift 的调用，因为名字只是另一条命令的参数。

目录会递归遍历。隐藏目录、`vendor` 和 `node_modules` 会跳过。如果传入的是文件，则不论扩展名都按 Markdown 读取。

## 如何读取 help

helpdrift 会执行二进制文件，不会去扫源码。帮助文本优先取 stdout；stdout 为空时取 stderr。进程即使非零退出，只要输出看起来像帮助文本，也会采用。

它识别的标题包括 `Usage`、`Commands`、`Available Commands`、`Flags`、`Options`、`Global Flags` 和 `Optional arguments`。旗标取自旗标列（两格以上空白之前的部分），因此描述里提到的名字不会变成新旗标。子命令名是 Commands 小节里缩进行的第一个词。

子命令 help 里 `Global Flags` 或 `Global Options` 下的旗标，只要根命令的文档写过，就算对上了。裸旗标对每个命令都算写过。

## 忽略文件

真实的 `--help` 格式并不统一，而且 Cobra 会加上 README 通常不会写的命令。一行一个条目。`#` 开头是注释。

```ignore
# 每个命令都忽略
--help
-h

# 只忽略根命令。root 或二进制名都表示根命令。
root:-v

# 只忽略一个子命令上的旗标
check:--timeout

# 整个子命令不参与比较
completion
help
```

本仓库的 [`.helpdriftignore`](.helpdriftignore) 列出了 Cobra 自带的 `help` 和 `completion`。它们会出现在 `--help` 里，但不是文档描述的那组命令。

## 输出

文本报告：

```output
helpdrift: drift detected

sync
  documented but missing from help:
    --nope
  in help but missing from docs:
    --extra

documented-only: 1
help-only: 1
```

没有漂移时打印 `helpdrift: no drift detected`。

JSON 表达同一件事：

```json
{
  "binary": "./mycli",
  "docs": "README.md",
  "command": "mycli",
  "drift": true,
  "counts": { "docsOnly": 1, "helpOnly": 1 },
  "issues": [
    { "command": "sync", "kind": "docs_only_flag", "name": "--nope" },
    { "command": "sync", "kind": "help_only_flag", "name": "--extra" }
  ]
}
```

`kind` 取值为 `docs_only_flag`、`help_only_flag`、`docs_only_subcommand` 或 `help_only_subcommand`。根命令在报告里写成 `root`。

文本标题对照：

- `documented but missing from help`：文档里有，help 里没有
- `in help but missing from docs`：help 里有，文档里没有

## 限制

- 只比较一层子命令，更深的嵌套命令不比较。
- 没有 Markdown 或 help 文本的语义模型。排版很特别的 help 需要写进忽略文件。
- 子命令必须是该行的第一个参数。`tool --config file sync` 不会记成子命令 `sync`。
- 续行会沿用上一行的命令，直到空行。
- helpdrift 不会修改它读到的文档。

## 开发

见 [CONTRIBUTING.md](CONTRIBUTING.md)。`go test ./...` 覆盖了无漂移、仅文档有的旗标、仅 help 有的旗标、子命令和忽略列表。CI 还会用本仓库编出的二进制检查本文件和 [README.md](README.md)。
