package jekyll

import (
	"github.com/alan22333/inkdesk/internal/engine"
)

func str(key, label, help string) engine.Field {
	return engine.Field{Path: []string{key}, Label: label, Help: help, Type: engine.TypeString}
}

func boolean(key, label, help string) engine.Field {
	return engine.Field{Path: []string{key}, Label: label, Help: help, Type: engine.TypeBool}
}

func siteSchema() engine.ConfigSchema {
	return engine.ConfigSchema{
		ID:    "site",
		Label: "站点配置（Jekyll）",
		File:  "_config.yml",
		Groups: []engine.FieldGroup{
			{Label: "基本", Fields: []engine.Field{
				str("title", "站点标题", "显示在页面标题与模板中"),
				str("description", "站点描述", "用于 SEO 与页面摘要"),
				str("url", "站点地址", "例如 https://example.com（不带末尾斜杠）"),
				str("baseurl", "子路径", "部署在子目录时填写，例如 /blog；根目录留空"),
				str("lang", "语言", "例如 zh-CN 或 en"),
				str("timezone", "时区", "例如 Asia/Shanghai"),
				str("theme", "主题", "使用的 gem 主题名称（或留空使用本地 _layouts）"),
			}},
			{Label: "构建", Fields: []engine.Field{
				str("permalink", "永久链接样式", "date、pretty、none、ordinal，或 /:year/:month/:day/:title/ 这样的模式"),
				engine.Field{Path: []string{"markdown"}, Label: "Markdown 引擎", Help: "kramdown 或 CommonMark（GitHub Pages 常用）", Type: engine.TypeSelect, Options: []engine.Option{
					{Value: "kramdown", Label: "kramdown"},
					{Value: "CommonMark", Label: "CommonMark"},
				}},
				boolean("future", "显示未来日期的文章", "false 时不构建日期在未来的文章"),
				boolean("unpublished", "显示未发布的文章", "false 时保留 published: false 的文章不出现在站点中"),
				boolean("show_excerpts", "在首页显示摘要", "在文章列表里显示摘要"),
				boolean("incremental", "增量构建", "只重新构建改动过的文件"),
				boolean("strict_front_matter", "严格 Front Matter", "Front Matter YAML 有错误时直接构建失败，而不是忽略"),
			}},
		},
	}
}
