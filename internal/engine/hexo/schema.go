package hexo

import "github.com/alan22333/inkdesk/internal/engine"

// Field constructors keep the schema tables readable.
func fString(path, label, help string) engine.Field {
	return engine.Field{Path: splitPath(path), Label: label, Help: help, Type: engine.TypeString}
}

func fText(path, label, help string) engine.Field {
	return engine.Field{Path: splitPath(path), Label: label, Help: help, Type: engine.TypeText}
}

func fNumber(path, label, help string) engine.Field {
	return engine.Field{Path: splitPath(path), Label: label, Help: help, Type: engine.TypeNumber}
}

func fBool(path, label, help string) engine.Field {
	return engine.Field{Path: splitPath(path), Label: label, Help: help, Type: engine.TypeBool}
}

func fList(path, label, help string) engine.Field {
	return engine.Field{Path: splitPath(path), Label: label, Help: help, Type: engine.TypeList}
}

func fMap(path, label, help string) engine.Field {
	return engine.Field{Path: splitPath(path), Label: label, Help: help, Type: engine.TypeMap}
}

func fSelect(path, label, help string, values ...string) engine.Field {
	opts := make([]engine.Option, len(values))
	for i, v := range values {
		opts[i] = engine.Option{Value: v, Label: v}
	}
	return engine.Field{Path: splitPath(path), Label: label, Help: help, Type: engine.TypeSelect, Options: opts}
}

func splitPath(path string) []string {
	var out []string
	start := 0
	for i := 0; i <= len(path); i++ {
		if i == len(path) || path[i] == '.' {
			out = append(out, path[start:i])
			start = i + 1
		}
	}
	return out
}

// siteSchema describes the commonly edited fields of _config.yml.
func siteSchema(file string) engine.ConfigSchema {
	return engine.ConfigSchema{
		ID:    "site",
		Label: "站点配置",
		File:  file,
		Groups: []engine.FieldGroup{
			{Label: "站点信息", Fields: []engine.Field{
				fString("title", "标题", "站点标题，显示在浏览器标签和页头"),
				fString("subtitle", "副标题", "站点副标题"),
				fText("description", "描述", "用于搜索引擎和社交分享的站点描述"),
				fString("keywords", "关键词", "逗号分隔的站点关键词"),
				fString("author", "作者", "在文章和版权信息中显示的作者名"),
				fString("language", "语言", "站点语言，例如 zh-CN、en"),
				fString("timezone", "时区", "站点时区，例如 Asia/Shanghai；留空使用本机时区"),
			}},
			{Label: "网址", Fields: []engine.Field{
				fString("url", "站点地址", "发布后的完整网址，例如 https://example.com"),
				fString("permalink", "文章永久链接", "例如 :year/:month/:day/:title/"), // token list is documented below
				fBool("pretty_urls.trailing_index", "保留 index.html", "链接末尾是否保留 index.html"),
				fBool("pretty_urls.trailing_html", "保留 .html", "链接末尾是否保留 .html"),
			}},
			{Label: "目录", Fields: []engine.Field{
				fString("source_dir", "内容目录", "文章、页面和资源的目录，默认 source"),
				fString("public_dir", "输出目录", "生成的静态文件目录，默认 public"),
				fString("tag_dir", "标签目录", "标签页面在输出目录中的子目录"),
				fString("archive_dir", "归档目录", "归档页面在输出目录中的子目录"),
				fString("category_dir", "分类目录", "分类页面在输出目录中的子目录"),
				fString("code_dir", "代码目录", "代码片段的输出子目录"),
				fString("i18n_dir", "多语言目录", "多语言资源的目录模板"),
				fList("skip_render", "跳过渲染", "原样复制到输出目录的路径，每条一行"),
			}},
			{Label: "写作", Fields: []engine.Field{
				fString("new_post_name", "新文章文件名", "例如 :title.md，可用 :year :month :day :title :hash"),
				fSelect("default_layout", "默认版式", "新建文章时使用的布局", "post", "page", "draft"),
				fString("default_category", "默认分类", "没有分类的文章使用的分类"),
				fSelect("updated_option", "更新时间来源", "未设置 updated 字段时如何决定更新时间", "mtime", "date", "empty"),
				fBool("titlecase", "标题自动大写", "把标题中的单词首字母转为大写"),
				fNumber("filename_case", "文件名大小写", "0 保持原样，1 全小写，2 全大写"),
				fBool("render_drafts", "渲染草稿", "生成站点时包含 _drafts 目录"),
				fBool("post_asset_folder", "文章资源文件夹", "每篇文章配一个同名资源文件夹"),
				fBool("relative_link", "相对链接", "使用相对路径而不是根路径"),
				fBool("future", "包含未来文章", "生成站点时包含日期在未来的文章"),
				fString("date_format", "日期格式", "例如 YYYY-MM-DD"),
				fString("time_format", "时间格式", "例如 HH:mm:ss"),
			}},
			{Label: "首页与分页", Fields: []engine.Field{
				fString("index_generator.path", "首页路径", "首页的相对路径，留空为站点根路径"),
				fNumber("index_generator.per_page", "首页每页文章数", "0 表示不分页"),
				fString("index_generator.order_by", "首页排序", "例如 -date 表示按日期倒序"),
				fNumber("per_page", "每页文章数", "归档、标签、分类页每页显示的文章数"),
				fString("pagination_dir", "分页目录", "分页链接的目录名"),
			}},
			{Label: "外部链接", Fields: []engine.Field{
				fBool("external_link.enable", "新窗口打开外部链接", "是否在外部链接上增加 target=_blank"),
				fSelect("external_link.field", "作用范围", "对整站链接生效，或仅对文章正文生效", "site", "post"),
				fString("external_link.exclude", "排除的域名", "不按外部链接处理的域名，逗号分隔"),
				fBool("meta_generator", "输出 meta 生成器", "在页面头部输出 Hexo 版本标记"),
			}},
			{Label: "代码高亮", Fields: []engine.Field{
				fSelect("syntax_highlighter", "高亮器", "代码高亮使用的渲染器", "highlight.js", "prismjs", "none"),
				fBool("highlight.line_number", "显示行号", "使用 highlight.js 时在代码块左侧显示行号"),
				fBool("highlight.auto_detect", "自动识别语言", "未指定语言的代码块自动识别"),
				fString("highlight.tab_replace", "Tab 替换", "用该字符串替换代码中的 Tab"),
				fBool("highlight.wrap", "包裹代码块", "在代码块外层包裹 <figure>"),
				fBool("highlight.hljs", "使用 hljs 类名", "按 highlight.js 的类名规则输出"),
				fBool("prismjs.preprocess", "Prism 预处理", "使用 prismjs 时对代码做预处理"),
				fBool("prismjs.line_number", "Prism 行号", "使用 prismjs 时显示行号"),
				fString("prismjs.tab_replace", "Prism Tab 替换", "用该字符串替换代码中的 Tab"),
			}},
			{Label: "主题与部署", Fields: []engine.Field{
				fString("theme", "主题", "themes 目录下的主题名"),
				fString("deploy.type", "部署类型", "hexo deploy 使用的部署插件，留空表示不使用"),
			}},
			{Label: "插件：搜索与订阅", Fields: []engine.Field{
				fString("search.path", "搜索索引文件", "站内搜索生成的索引文件路径"),
				fString("search.field", "搜索字段", "参与搜索的字段，例如 post"),
				fSelect("search.format", "搜索内容格式", "索引中正文的格式", "striptags", "html", "raw"),
				fNumber("search.limit", "搜索内容长度限制", "每条索引最多保留的字符数"),
				fString("sitemap.path", "站点地图路径", "sitemap.xml 的输出路径"),
				fSelect("feed.type", "订阅格式", "RSS 订阅文件的格式", "atom", "rss2"),
				fString("feed.path", "订阅文件路径", "例如 atom.xml"),
				fNumber("feed.limit", "订阅文章数", "订阅文件中包含的最新文章数量"),
			}},
			{Label: "Markdown", Fields: []engine.Field{
				fSelect("markdown.preset", "Markdown 预设", "hexo-renderer-markdown-it 的预设", "default", "commonmark", "zero"),
				fBool("markdown.render.html", "允许 HTML", "Markdown 中允许内嵌 HTML"),
				fBool("markdown.render.breaks", "换行即分段", "单个换行符渲染为 <br>"),
				fBool("markdown.render.linkify", "自动识别链接", "把纯文本 URL 渲染为链接"),
				fBool("markdown.render.typographer", "排版替换", "替换引号、破折号等为排版字符"),
			}},
		},
	}
}

// nextThemeSchema describes the commonly edited fields of the NexT theme
// config. Anything else is still editable through the raw YAML editor.
func nextThemeSchema(file string) engine.ConfigSchema {
	return engine.ConfigSchema{
		ID:    "theme",
		Label: "主题配置（NexT）",
		File:  file,
		Groups: []engine.FieldGroup{
			{Label: "外观", Fields: []engine.Field{
				fSelect("scheme", "主题方案", "NexT 的四种外观方案", "Muse", "Mist", "Pisces", "Gemini"),
				fBool("darkmode", "暗黑模式", "自动切换暗黑模式"),
				fString("custom_logo", "自定义 Logo", "图片路径；Mist 方案不支持"),
				fString("favicon.small", "小图标", "16×16 浏览器标签图标路径"),
				fString("favicon.medium", "中图标", "32×32 图标路径"),
				fString("favicon.apple_touch_icon", "iOS 主屏图标", "Apple Touch Icon 路径"),
				fString("favicon.safari_pinned_tab", "Safari 固定标签图标", "Safari pinned tab 图标路径"),
				fBool("site_state", "侧边栏站点数据", "在侧边栏显示文章数、分类数和标签数"),
			}},
			{Label: "菜单", Fields: []engine.Field{
				fMap("menu", "菜单项", "每行一项：名称: 链接 || 图标类名"),
				fBool("menu_settings.icons", "显示菜单图标", "在菜单项旁显示 Font Awesome 图标"),
				fBool("menu_settings.badges", "显示徽章", "在菜单项上显示分类、标签的数量徽章"),
			}},
			{Label: "侧边栏", Fields: []engine.Field{
				fSelect("sidebar.position", "侧边栏位置", "侧边栏在页面左侧还是右侧", "left", "right"),
				fNumber("sidebar.width_expanded", "展开宽度", "移动端展开时的宽度（像素）"),
				fNumber("sidebar.width_dual_column", "双栏宽度", "Pisces / Gemini 桌面端的侧边栏宽度"),
				fSelect("sidebar.display", "显示方式", "侧边栏何时展开", "post", "always", "hide", "remove"),
				fNumber("sidebar.padding", "内边距", "侧边栏内边距（像素）"),
				fNumber("sidebar.offset", "顶部偏移", "侧边栏距离顶部菜单栏的距离（像素）"),
			}},
			{Label: "头像与社交", Fields: []engine.Field{
				fString("avatar.url", "头像地址", "头像图片路径或 URL"),
				fBool("avatar.rounded", "圆形头像", "头像显示为圆形"),
				fBool("avatar.rotated", "悬停旋转", "鼠标悬停时头像旋转"),
				fMap("social", "社交链接", "每行一项：名称: 链接 || 图标类名"),
				fBool("social_icons.enable", "显示社交图标", "在侧边栏显示社交链接及图标"),
				fBool("social_icons.icons_only", "仅显示图标", "只显示图标，不显示名称"),
				fBool("social_icons.transition", "图标过渡动画", "悬停时显示过渡效果"),
			}},
			{Label: "文章目录", Fields: []engine.Field{
				fBool("toc.enable", "显示文章目录", "在文章页侧边栏显示目录"),
				fBool("toc.number", "目录编号", "自动为目录添加列表编号"),
				fBool("toc.wrap", "目录换行", "标题过长时换行显示"),
				fBool("toc.expand_all", "展开全部目录", "显示所有级别而不是仅当前部分"),
				fNumber("toc.max_depth", "最大目录深度", "生成目录的最大标题级别"),
			}},
			{Label: "文章", Fields: []engine.Field{
				fBool("excerpt_description", "用摘要作为文章摘要", "使用 front-matter 中的 description 作为摘要"),
				fBool("read_more_btn", "阅读全文按钮", "首页摘要下方显示阅读全文按钮"),
				fBool("post_meta.item_text", "元数据文字说明", "在文章日期、分类前显示文字说明"),
				fBool("post_meta.created_at", "显示发布日期", "在文章中显示发布日期"),
				fBool("post_meta.updated_at.enable", "显示更新日期", "在文章中显示更新日期"),
				fBool("post_meta.updated_at.another_day", "更新日期仅显示不同天", "发布日期与更新日期同天时只显示一次"),
				fBool("post_meta.categories", "显示文章分类", "在文章元数据中显示分类"),
				fBool("symbols_count_time.separated_meta", "字数统计单独显示", "字数统计显示在元数据下方"),
				fBool("symbols_count_time.item_text_total", "字数统计文字说明", "显示字数统计的文字标签"),
				fBool("tag_icon", "标签图标", "在标签列表中显示图标"),
				fBool("related_posts.enable", "相关文章", "在文章底部显示相关热门文章（需要插件）"),
				fBool("post_edit.enable", "编辑此文章链接", "在文章底部显示跳转源码编辑的链接"),
				fString("post_edit.url", "编辑链接前缀", "例如 https://github.com/用户名/仓库/edit/分支/目录/"),
				fSelect("post_navigation", "上一篇 / 下一篇", "文章底部导航的方向", "left", "right"),
			}},
			{Label: "页脚", Fields: []engine.Field{
				fBool("footer.powered", "显示 Hexo 与 NexT 版权", "页脚显示由 Hexo & NexT 驱动"),
				fBool("footer.beian.enable", "显示备案信息", "显示 ICP 备案和公安备案信息"),
				fString("footer.beian.icp", "ICP 备案号", "例如 京ICP备00000000号"),
				fString("footer.beian.gongan_id", "公安备案的编号", "公安备案号中的数字部分"),
				fString("footer.beian.gongan_num", "公安备案号", "完整的公安备案号"),
				fString("footer.icon.name", "页脚图标", "年份与版权之间的 Font Awesome 图标"),
				fBool("footer.icon.animated", "页脚图标动画", "为页脚图标添加动画"),
				fString("footer.icon.color", "页脚图标颜色", "十六进制颜色值，例如 #000000"),
			}},
			{Label: "代码块", Fields: []engine.Field{
				fString("codeblock.theme.light", "代码高亮主题（亮）", "代码块在亮色模式下的 highlight.js 主题"),
				fString("codeblock.theme.dark", "代码高亮主题（暗）", "代码块在暗色模式下的 highlight.js 主题"),
				fString("codeblock.prism.light", "Prism 主题（亮）", "使用 Prism 时的亮色主题"),
				fString("codeblock.prism.dark", "Prism 主题（暗）", "使用 Prism 时的暗色主题"),
				fBool("codeblock.copy_button.enable", "复制按钮", "在代码块上显示复制按钮"),
				fSelect("codeblock.copy_button.style", "复制按钮样式", "复制按钮的外观", "default", "flat", "mac"),
				fBool("codeblock.fold.enable", "折叠代码块", "折叠过长的代码块"),
				fNumber("codeblock.fold.height", "折叠高度", "超过该高度（像素）的代码块默认折叠"),
			}},
			{Label: "阅读进度与返回顶部", Fields: []engine.Field{
				fBool("back2top.enable", "返回顶部按钮", "页面滚动后显示返回顶部按钮"),
				fBool("back2top.sidebar", "侧边栏返回顶部", "在侧边栏显示返回顶部按钮"),
				fBool("back2top.scrollpercent", "显示滚动百分比", "在返回顶部按钮中显示进度百分比"),
				fBool("reading_progress.enable", "阅读进度条", "页面顶部显示阅读进度条"),
				fSelect("reading_progress.start_at", "进度条起点", "进度条从左侧还是右侧开始", "left", "right"),
				fSelect("reading_progress.position", "进度条位置", "进度条在页面顶部还是底部", "top", "bottom"),
				fBool("reading_progress.reversed", "进度条反向", "进度条反向增长"),
				fString("reading_progress.color", "进度条颜色", "十六进制颜色值"),
				fString("reading_progress.height", "进度条高度", "例如 3px"),
			}},
			{Label: "动画与性能", Fields: []engine.Field{
				fBool("motion.enable", "页面动画", "使用 Animate.css 为页面元素添加动画"),
				fBool("motion.async", "异步加载动画", "异步加载动画脚本"),
				fNumber("motion.duration", "动画时长", "动画持续时间（毫秒）"),
				fBool("pace.enable", "加载进度条", "页面加载时显示进度条"),
				fSelect("pace.color", "进度条颜色", "加载进度条的颜色", "black", "blue", "green", "orange", "pink", "purple", "red", "silver", "white", "yellow"),
				fSelect("pace.theme", "进度条样式", "加载进度条的样式", "minimal", "flash", "barber-shop", "mac-osx", "big-counter", "center-circle", "fill-left", "flat-top", "loading-bar"),
				fBool("pjax", "Pjax 无刷新跳转", "站内跳转时不刷新整页"),
				fBool("fancybox", "图片查看器", "点击图片时放大查看"),
				fBool("mediumzoom", "MediumZoom 图片放大", "点击图片时以 Medium 风格放大"),
				fBool("lazyload", "图片懒加载", "在图片进入可视区域时才加载"),
				fBool("pangu", "中英文混排空格", "自动在中英文之间插入空格"),
				fBool("exturl", "外部链接加密跳转", "把外部链接转为 Base64 跳转页面"),
				fBool("exturl_icon", "外部链接图标", "为外部链接添加图标"),
				fBool("quicklink.enable", "链接预取", "鼠标悬停时预取站内链接"),
				fBool("quicklink.home", "预取首页链接", "在首页启用预取"),
				fBool("quicklink.archive", "预取归档链接", "在归档页启用预取"),
				fBool("quicklink.delay", "延迟初始化预取", "页面加载完成后再初始化"),
				fNumber("quicklink.timeout", "预取超时", "浏览器空闲预取的时间（毫秒）"),
				fBool("quicklink.priority", "预取低优先级", "使用较低的预取优先级"),
			}},
			{Label: "评论", Fields: []engine.Field{
				fSelect("comments.style", "评论切换样式", "多个评论系统之间的切换方式", "tabs", "buttons"),
				fSelect("comments.active", "默认评论系统", "默认显示的评论系统", "disqus", "disqusjs", "changyan", "livere", "gitalk", "utterances"),
				fBool("comments.storage", "记住访客选择", "记住访客选择的评论系统"),
				fBool("comments.lazyload", "评论懒加载", "滚动到评论区时再加载"),
				fBool("disqus.enable", "Disqus", "启用 Disqus 评论"),
				fString("disqus.shortname", "Disqus shortname", "Disqus 站点的 shortname"),
				fBool("utterances.enable", "Utterances", "启用基于 GitHub Issues 的 Utterances 评论"),
				fString("utterances.repo", "Utterances 仓库", "用户名/仓库名"),
				fString("utterances.issue_term", "Utterances 匹配方式", "例如 pathname、title、url"),
				fString("utterances.theme", "Utterances 主题", "例如 github-light"),
				fBool("gitalk.enable", "Gitalk", "启用基于 GitHub Issues 的 Gitalk 评论"),
				fString("gitalk.repo", "Gitalk 仓库", "仓库名"),
				fString("gitalk.client_id", "Gitalk Client ID", "GitHub OAuth App 的 Client ID"),
				fString("gitalk.client_secret", "Gitalk Client Secret", "GitHub OAuth App 的 Client Secret"),
				fString("gitalk.admin_user", "Gitalk 管理员", "有权限初始化 Issue 的 GitHub 用户名"),
			}},
			{Label: "统计与搜索", Fields: []engine.Field{
				fBool("busuanzi_count.enable", "不蒜子统计", "显示访问量和阅读量统计"),
				fBool("busuanzi_count.total_visitors", "站点总访客数", "显示全站访客数"),
				fBool("busuanzi_count.total_views", "站点总访问量", "显示全站访问量"),
				fBool("busuanzi_count.post_views", "文章阅读量", "显示每篇文章的阅读量"),
				fString("google_analytics.tracking_id", "Google Analytics ID", "例如 G-XXXXXXXX 或 UA-XXXXXXXX-X"),
				fBool("local_search.enable", "站内搜索", "启用本地搜索"),
			}},
		},
	}
}
