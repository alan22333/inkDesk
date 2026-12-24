package hugo

import (
	"github.com/alan22333/inkdesk/internal/engine"
)

func str(key, label, help string) engine.Field {
	return engine.Field{Path: []string{key}, Label: label, Help: help, Type: engine.TypeString}
}

func boolean(key, label, help string) engine.Field {
	return engine.Field{Path: []string{key}, Label: label, Help: help, Type: engine.TypeBool}
}

func number(key, label, help string) engine.Field {
	return engine.Field{Path: []string{key}, Label: label, Help: help, Type: engine.TypeNumber}
}

func list(key, label, help string) engine.Field {
	return engine.Field{Path: []string{key}, Label: label, Help: help, Type: engine.TypeList}
}

func siteSchema(file string) engine.ConfigSchema {
	return engine.ConfigSchema{
		ID:    "site",
		Label: "站点配置（Hugo）",
		File:  file,
		Groups: []engine.FieldGroup{
			{Label: "基本", Fields: []engine.Field{
				str("baseURL", "站点地址", "站点的根 URL，例如 https://example.com/"),
				str("title", "站点标题", "显示在浏览器标签和页面顶部"),
				str("languageCode", "语言代码", "例如 zh-CN 或 en-us"),
				str("defaultContentLanguage", "默认内容语言", "多语言站点默认使用的语言键"),
				str("theme", "主题", "themes/ 目录下的主题目录名"),
				boolean("enableRobotsTXT", "生成 robots.txt", "生成默认的 robots.txt"),
				boolean("enableEmoji", "启用 Emoji", "把 :emoji: 短代码替换为表情"),
				boolean("hasCJKLanguage", "内容含中日韩文字", "按中文/日文/韩文习惯统计字数与摘要"),
				number("summaryLength", "摘要长度", "首页摘要默认的词数"),
				boolean("pluralizeListTitles", "标题复数化", "英文列表标题自动复数化"),
				list("disableKinds", "禁用的页面类型", "例如 taxonomy、term、RSS、sitemap"),
			}},
			{Label: "构建", Fields: []engine.Field{
				str("publishDir", "输出目录", "默认 public"),
				boolean("buildDrafts", "构建时包含草稿", "对应 --buildDrafts"),
				boolean("buildFuture", "构建时包含未来日期的文章", "对应 --buildFuture"),
				boolean("buildExpired", "构建时包含已过期的文章", "对应 --buildExpired"),
				boolean("cleanDestinationDir", "构建前清空输出目录", "对应 --cleanDestinationDir"),
				boolean("uglyURLs", "使用 .html 后缀", "关闭时使用以 / 结尾的漂亮 URL"),
				boolean("relativeURLs", "相对 URL", "站点部署在子路径时使用相对链接"),
				boolean("canonifyURLs", "绝对化 URL", "把相对链接转换为绝对链接"),
				boolean("enableGitInfo", "读取 Git 信息", "把最近提交时间/作者写入页面"),
			}},
		},
	}
}
