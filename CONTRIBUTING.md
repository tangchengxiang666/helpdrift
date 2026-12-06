# Contributing

helpdrift is a CI gate. Changes should keep the command a checker: it reports drift and exits non-zero. It does not rewrite documentation.

## Develop

Go 1.22 or newer:

```shell
go test ./...
go build -o helpdrift .
./helpdrift check --binary ./helpdrift --docs README.md --ignore .helpdriftignore
./helpdrift check --binary ./helpdrift --docs README.zh-CN.md --ignore .helpdriftignore
```

Fixtures live in `testdata/`. Do not put API keys, tokens, private keys, or other secret-shaped strings in fixtures or examples. GitHub push protection rejects those commits.

When you change flags or subcommands, update both `README.md` and `README.zh-CN.md` in the same change. The CI job runs helpdrift against those files.

## Commits

Use [Conventional Commits](https://www.conventionalcommits.org/), for example `feat: add a timeout flag` or `fix: parse global flags`.

## 参与贡献

helpdrift 是 CI 门禁，不是文档生成器。请不要加入自动改写 README 的行为。

本地验证：

```shell
go test ./...
go build -o helpdrift .
./helpdrift check --binary ./helpdrift --docs README.md --ignore .helpdriftignore
```

修改旗标或子命令时，请同时更新 `README.md` 和 `README.zh-CN.md`。夹具和示例里不要写入任何密钥、令牌或私钥材料。
