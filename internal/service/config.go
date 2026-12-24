package service

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/tomlio"
	"github.com/alan22333/inkdesk/internal/yamlio"
	"gopkg.in/yaml.v3"
)

// ConfigService reads and edits the site and theme YAML configs.
type ConfigService struct {
	core *Core
}

func NewConfigService(core *Core) *ConfigService { return &ConfigService{core: core} }

// ConfigValue is the current value of one schema field.
type ConfigValue struct {
	Path    []string `json:"path"`
	Present bool     `json:"present"`
	Value   any      `json:"value"`
}

// Pair is one entry of an ordered map value (e.g. the NexT menu).
type Pair struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// ConfigFile is one config file with its schema, raw text and field values.
type ConfigFile struct {
	Schema   engine.ConfigSchema `json:"schema"`
	Exists   bool                `json:"exists"`
	Raw      string              `json:"raw"`
	Values   []ConfigValue       `json:"values"`
	Comments map[string]string   `json:"comments"` // dotted path -> original comment
	Error    string              `json:"error,omitempty"`
}

// List returns every config file of the open site.
func (s *ConfigService) List() ([]ConfigFile, error) {
	site, err := s.core.open()
	if err != nil {
		return nil, err
	}
	schemas := site.eng.ConfigSchemas(site.root)
	out := make([]ConfigFile, 0, len(schemas))
	for _, sc := range schemas {
		out = append(out, s.read(site, sc))
	}
	return out, nil
}

func (s *ConfigService) schemaByID(site *openSite, id string) (engine.ConfigSchema, error) {
	for _, sc := range site.eng.ConfigSchemas(site.root) {
		if sc.ID == id {
			return sc, nil
		}
	}
	return engine.ConfigSchema{}, errf("config.schema", "", "没有找到配置方案：%q", id)
}

func (s *ConfigService) read(site *openSite, sc engine.ConfigSchema) ConfigFile {
	cf := ConfigFile{Schema: sc, Values: []ConfigValue{}, Comments: map[string]string{}}
	raw, err := os.ReadFile(site.abs(sc.File))
	if err != nil {
		return cf
	}
	cf.Exists = true
	cf.Raw = string(raw)
	if sc.ReadOnly {
		cf.Values = []ConfigValue{}
		cf.Comments = map[string]string{}
		return cf
	}
	doc, err := loadConfigDoc(sc.File, cf.Raw)
	if err != nil {
		cf.Error = err.Error()
		return cf
	}
	if isTOMLConfig(sc.File) {
		cf.Comments = map[string]string{}
	} else {
		cf.Comments = collectComments(cf.Raw)
	}
	for _, g := range sc.Groups {
		for _, f := range g.Fields {
			cf.Values = append(cf.Values, readValue(doc, f))
		}
	}
	return cf
}

// configDoc is the document interface shared by YAML and TOML configs.
type configDoc interface {
	Node(path ...string) *yaml.Node
	Keys(path ...string) []string
	Raw(path ...string) string
	Set(path []string, v any) error
	SetRaw(path []string, raw string) error
	SetNode(path []string, val *yaml.Node) error
	Delete(path []string) error
	Text() string
}

func isTOMLConfig(file string) bool {
	return strings.HasSuffix(strings.ToLower(file), ".toml")
}

func loadConfigDoc(file, text string) (configDoc, error) {
	if isTOMLConfig(file) {
		return tomlio.Load(text)
	}
	return yamlio.Load(text)
}

func readValue(doc configDoc, f engine.Field) ConfigValue {
	cv := ConfigValue{Path: f.Path}
	n := doc.Node(f.Path...)
	if n == nil {
		return cv
	}
	cv.Present = true
	switch f.Type {
	case engine.TypeBool:
		var v bool
		if n.Decode(&v) == nil {
			cv.Value = v
		}
	case engine.TypeNumber:
		var v float64
		if n.Decode(&v) == nil {
			cv.Value = v
		}
	case engine.TypeList:
		var v []string
		if n.Decode(&v) == nil {
			if v == nil {
				v = []string{}
			}
			cv.Value = v
		}
	case engine.TypeMap:
		pairs := []Pair{}
		if n.Kind == yaml.MappingNode {
			for i := 0; i+1 < len(n.Content); i += 2 {
				pairs = append(pairs, Pair{Key: n.Content[i].Value, Value: n.Content[i+1].Value})
			}
		}
		cv.Value = pairs
	default: // string, text, select
		if n.Kind == yaml.ScalarNode {
			cv.Value = n.Value
		} else {
			var v string
			if n.Decode(&v) == nil {
				cv.Value = v
			}
		}
	}
	return cv
}

// collectComments returns the comment above each mapping key (and inline
// comment after its value), keyed by dotted path.
func collectComments(raw string) map[string]string {
	out := map[string]string{}
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil || len(doc.Content) == 0 {
		return out
	}
	var walk func(n *yaml.Node, prefix string)
	walk = func(n *yaml.Node, prefix string) {
		if n.Kind != yaml.MappingNode {
			return
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			key, val := n.Content[i], n.Content[i+1]
			p := key.Value
			if prefix != "" {
				p = prefix + "." + key.Value
			}
			parts := []string{}
			if c := cleanComment(key.HeadComment); c != "" {
				parts = append(parts, c)
			}
			if c := cleanComment(val.LineComment); c != "" {
				parts = append(parts, c)
			}
			if len(parts) > 0 {
				out[p] = strings.Join(parts, "\n")
			}
			walk(val, p)
		}
	}
	root := doc.Content[0]
	walk(root, "")
	return out
}

func cleanComment(c string) string {
	if c == "" {
		return ""
	}
	lines := strings.Split(c, "\n")
	for i, l := range lines {
		l = strings.TrimSpace(l)
		l = strings.TrimPrefix(l, "#")
		lines[i] = strings.TrimSpace(l)
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// findField locates a schema field by path.
func findField(sc engine.ConfigSchema, path []string) (engine.Field, bool) {
	for _, g := range sc.Groups {
		for _, f := range g.Fields {
			if len(f.Path) == len(path) {
				match := true
				for i := range path {
					if f.Path[i] != path[i] {
						match = false
						break
					}
				}
				if match {
					return f, true
				}
			}
		}
	}
	return engine.Field{}, false
}

// SetValue updates one schema field and returns the refreshed config.
func (s *ConfigService) SetValue(schemaID string, path []string, value any) (ConfigFile, error) {
	site, err := s.core.open()
	if err != nil {
		return ConfigFile{}, err
	}
	sc, err := s.schemaByID(site, schemaID)
	if err != nil {
		return ConfigFile{}, err
	}
	if sc.ReadOnly {
		return ConfigFile{}, errf("config.readonly", "该配置文件只支持查看，请用外部编辑器修改", "这个配置文件不支持在 InkDesk 中直接修改")
	}
	field, ok := findField(sc, path)
	if !ok {
		return ConfigFile{}, errf("config.field", "", "配置项不在表单范围内：%s", strings.Join(path, "."))
	}
	cf := s.read(site, sc)
	if cf.Error != "" {
		return ConfigFile{}, errf("config.parse", "修正原始 YAML 中的语法错误后再用表单编辑", "配置文件当前无法解析：%s", cf.Error)
	}
	doc, err := loadConfigDoc(sc.File, cf.Raw)
	if err != nil {
		return ConfigFile{}, errf("config.parse", "", "配置文件当前无法解析：%v", err)
	}
	node, err := nodeFromValue(field.Type, value)
	if err != nil {
		return ConfigFile{}, errf("config.value", "", "值不合法：%v", err)
	}
	if err := doc.SetNode(path, node); err != nil {
		return ConfigFile{}, errf("config.set", "", "更新配置失败：%v", err)
	}
	if err := s.writeConfig(site, sc.File, cf.Exists, doc.Text(), cf.Raw); err != nil {
		return ConfigFile{}, err
	}
	return s.read(site, sc), nil
}

// nodeFromValue converts a JSON value into a YAML node of the field's type.
func nodeFromValue(t engine.FieldType, value any) (*yaml.Node, error) {
	switch t {
	case engine.TypeBool:
		b, ok := value.(bool)
		if !ok {
			return nil, badType("布尔值")
		}
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(b)}, nil
	case engine.TypeNumber:
		f, ok := value.(float64)
		if !ok {
			if i, ok2 := value.(int); ok2 {
				f = float64(i)
			} else {
				return nil, badType("数字")
			}
		}
		if f == float64(int64(f)) {
			return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.FormatInt(int64(f), 10)}, nil
		}
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!float", Value: strconv.FormatFloat(f, 'g', -1, 64)}, nil
	case engine.TypeList:
		items, err := stringList(value)
		if err != nil {
			return nil, badType("字符串列表")
		}
		node := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		for _, s := range items {
			node.Content = append(node.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s})
		}
		return node, nil
	case engine.TypeMap:
		pairs, err := pairList(value)
		if err != nil {
			return nil, badType("键值列表")
		}
		node := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		for _, p := range pairs {
			node.Content = append(node.Content,
				&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: p.Key},
				&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: p.Value},
			)
		}
		return node, nil
	default:
		str, ok := value.(string)
		if !ok {
			if value == nil {
				str = ""
			} else {
				return nil, badType("字符串")
			}
		}
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: str}, nil
	}
}

func badType(want string) error { return errors.New("应为" + want) }

func stringList(value any) ([]string, error) {
	switch v := value.(type) {
	case []string:
		return v, nil
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, errors.New("列表项必须都是字符串")
			}
			out = append(out, s)
		}
		return out, nil
	case nil:
		return []string{}, nil
	}
	return nil, errors.New("不是列表")
}

func pairList(value any) ([]Pair, error) {
	switch v := value.(type) {
	case []Pair:
		return v, nil
	case []any:
		out := make([]Pair, 0, len(v))
		for _, item := range v {
			m, ok := item.(map[string]any)
			if !ok {
				return nil, errors.New("每一项必须是 {key, value}")
			}
			key, _ := m["key"].(string)
			val, ok := m["value"].(string)
			if !ok {
				val = ""
			}
			if strings.TrimSpace(key) == "" {
				return nil, errors.New("键不能为空")
			}
			out = append(out, Pair{Key: key, Value: val})
		}
		return out, nil
	case nil:
		return []Pair{}, nil
	}
	return nil, errors.New("不是键值列表")
}

// SaveRaw validates and stores the raw YAML editor text.
func (s *ConfigService) SaveRaw(schemaID string, raw string) (ConfigFile, error) {
	site, err := s.core.open()
	if err != nil {
		return ConfigFile{}, err
	}
	sc, err := s.schemaByID(site, schemaID)
	if err != nil {
		return ConfigFile{}, err
	}
	if sc.ReadOnly {
		return ConfigFile{}, errf("config.readonly", "该配置文件只支持查看，请用外部编辑器修改", "这个配置文件不支持在 InkDesk 中直接修改")
	}
	if strings.TrimSpace(raw) != "" {
		if isTOMLConfig(sc.File) {
			var data map[string]any
			if _, err := toml.Decode(raw, &data); err != nil {
				return ConfigFile{}, errf("config.toml", "根据错误提示修正 TOML 语法", "TOML 语法错误：%v", err)
			}
		} else {
			var doc yaml.Node
			if err := yaml.Unmarshal([]byte(raw), &doc); err != nil {
				return ConfigFile{}, errf("config.yaml", "根据错误提示的行号修正 YAML 语法", "YAML 语法错误：%v", err)
			}
			if len(doc.Content) > 0 && doc.Content[0].Kind != yaml.MappingNode {
				return ConfigFile{}, errf("config.yaml", "配置文件顶层应为 键: 值 的映射", "YAML 的顶层必须是一个映射")
			}
		}
	}
	cf := s.read(site, sc)
	if err := s.writeConfig(site, sc.File, cf.Exists, raw, cf.Raw); err != nil {
		return ConfigFile{}, err
	}
	return s.read(site, sc), nil
}

// AddMenuItem appends one entry to the theme's `menu` mapping, keeping the
// rest of the file (comments included) byte-for-byte. It is offered after a
// standalone page is created so the page gets a navigation link.
func (s *ConfigService) AddMenuItem(key string, value string) (ConfigFile, error) {
	site, err := s.core.open()
	if err != nil {
		return ConfigFile{}, err
	}
	sc, err := s.schemaByID(site, "theme")
	if err != nil {
		return ConfigFile{}, errf("config.menu", "该主题没有可编辑的菜单配置", "当前站点没有主题配置方案，无法添加菜单项")
	}
	key, value = strings.TrimSpace(key), strings.TrimSpace(value)
	if key == "" || value == "" {
		return ConfigFile{}, errf("config.menu", "", "菜单名称和链接不能为空")
	}
	if strings.ContainsAny(key, "\r\n:#") || strings.ContainsAny(value, "\r\n") {
		return ConfigFile{}, errf("config.menu", "菜单名称不能包含冒号或 #", "菜单项不合法：%q", key)
	}
	cf := s.read(site, sc)
	if cf.Error != "" {
		return ConfigFile{}, errf("config.parse", "修正原始 YAML 中的语法错误后再添加菜单项", "主题配置当前无法解析：%s", cf.Error)
	}
	doc, err := loadConfigDoc(sc.File, cf.Raw)
	if err != nil {
		return ConfigFile{}, errf("config.parse", "", "主题配置当前无法解析：%v", err)
	}
	menu := doc.Node("menu")
	if menu == nil || menu.Kind != yaml.MappingNode {
		return ConfigFile{}, errf("config.menu", "在主题配置的原始 YAML 中添加 menu 映射", "主题配置里没有 menu 映射，无法自动添加菜单项")
	}
	if doc.Node("menu", key) != nil {
		return ConfigFile{}, errf("config.menu.exists", "在主题配置的「菜单项」里修改已有的这一项", "菜单项「%s」已存在", key)
	}
	node := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
	if err := doc.SetNode([]string{"menu", key}, node); err != nil {
		return ConfigFile{}, errf("config.set", "", "添加菜单项失败：%v", err)
	}
	if err := s.writeConfig(site, sc.File, cf.Exists, doc.Text(), cf.Raw); err != nil {
		return ConfigFile{}, err
	}
	return s.read(site, sc), nil
}

func (s *ConfigService) writeConfig(site *openSite, rel string, existed bool, text, old string) error {
	if existed && text == old {
		return nil
	}
	if existed {
		if err := s.core.backup(site, rel, []byte(old)); err != nil {
			return errf("config.backup", "", "备份旧配置失败，未保存：%v", err)
		}
	}
	if err := writeFileAtomic(site.abs(rel), []byte(text), 0o644); err != nil {
		return errf("config.write", "", "写入配置失败：%v", err)
	}
	return nil
}
