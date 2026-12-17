package main

import (
	"path"
	"strings"
)

// layerAndModule 按 api/<模块> 或 internal/<层>/<模块> 解析包路径。
// admin、user、shared 等子目录归属同一个业务模块。
func layerAndModule(pkg string) (string, string) {
	root, rest, _ := strings.Cut(pkg, "/")
	if root == "internal" {
		root, rest, _ = strings.Cut(rest, "/")
	} else if root != "api" {
		return "", ""
	}
	module, _, _ := strings.Cut(rest, "/")
	return root, module
}

// dependencyIssue 检查生产代码对本模块内包的直接导入。具体实现由 server 装配。
func dependencyIssue(file, dependency string) string {
	from, owner := layerAndModule(path.Dir(file))
	to, target := layerAndModule(dependency)
	switch from {
	case "api":
		if to == "controller" || to == "service" || to == "repository" || to == "dao" {
			return "API 只定义协议，禁止依赖业务实现或持久化层"
		}
	case "controller":
		if to == "repository" || to == "dao" {
			return "Controller 禁止绕过 Service 访问持久化层"
		}
	case "service", "repository":
		if to == "api" || to == "controller" {
			return "业务与持久化层禁止反向依赖协议层"
		}
		if from == "repository" && to == "service" {
			return "Repository 禁止反向依赖 Service"
		}
		if to == "repository" && (owner == "" || owner != target) {
			return "禁止跨模块依赖 Repository，请通过所属模块的业务方法访问"
		}
		if from == "service" && to == "repository" {
			return "Service 应定义最小仓储接口，由 internal/server 注入实现"
		}
	}
	return ""
}
