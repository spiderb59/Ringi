# Go Security Defaults and `os.Root`

## Safe File Access (`os.Root`, Go 1.24+)

When serving or writing user-specified relative paths inside a base directory, use `os.OpenRoot(dir)` so the kernel/stdlib blocks `..` escapes and symlink traversal:

```go
root, err := os.OpenRoot("/var/lib/uploads")
if err != nil {
	return err
}
defer root.Close()
f, err := root.Open(relPath)
```

On Go < 1.24, resolve symlinks with `filepath.EvalSymlinks` and verify `filepath.Rel(base, target)` does not start with `..`.

## Sources

- Go Security Policy & `govulncheck` (`go.dev/security/vuln`)
- Go 1.24 Release Notes: `os.Root` and `crypto/rand.Text`
- OWASP Go Secure Coding Practices
