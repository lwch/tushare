// https://tushare.pro/document/2?doc_id=181

package tushare

// IndexClassify 申万行业分类
type IndexClassify struct {
	IndexCode    string             // 指数代码
	IndustryCode string             // 行业代码
	IndustryName string             // 行业名称
	ParentCode   string             // 父级代码
	Level        indexClassifyLevel // 行业层级
}

type indexClassifyOpt func(Args)

// IndexClassify 获取申万行业分类
func (cli *Client) IndexClassify(opts ...indexClassifyOpt) ([]IndexClassify, error) {
	args := make(Args)
	for _, o := range opts {
		o(args)
	}
	fields, data, err := cli.Call("index_classify", args,
		[]string{"index_code", "industry_name", "parent_code", "level", "industry_code"})
	if err != nil {
		return nil, err
	}
	var idxIndexCode, idxIndustryCode, idxIndustryName, idxParentCode, idxLevel int
	for i, field := range fields {
		switch field {
		case "index_code":
			idxIndexCode = i
		case "industry_code":
			idxIndustryCode = i
		case "industry_name":
			idxIndustryName = i
		case "parent_code":
			idxParentCode = i
		case "level":
			idxLevel = i
		}
	}
	items := make([]IndexClassify, len(data))
	toString := func(v any) string {
		if v == nil {
			return ""
		}
		return v.(string)
	}
	for i, item := range data {
		items[i] = IndexClassify{
			IndexCode:    toString(item[idxIndexCode]),
			IndustryCode: toString(item[idxIndustryCode]),
			IndustryName: toString(item[idxIndustryName]),
			ParentCode:   toString(item[idxParentCode]),
			Level:        indexClassifyLevel(toString(item[idxLevel])),
		}
	}
	return items, nil
}

type indexClassifyLevel string

const (
	IndexClassifyLevel1 indexClassifyLevel = "L1"
	IndexClassifyLevel2 indexClassifyLevel = "L2"
	IndexClassifyLevel3 indexClassifyLevel = "L3"
)

// WithIndexClassifyIndexCode 按指数代码查询
func WithIndexClassifyIndexCode(indexCode string) indexClassifyOpt {
	return func(args Args) {
		args["index_code"] = indexCode
	}
}

// WithIndexClassifyLevel 按行业层级查询
func WithIndexClassifyLevel(level indexClassifyLevel) indexClassifyOpt {
	return func(args Args) {
		args["level"] = level
	}
}

// WithIndexClassifyParentCode 按父级代码查询
func WithIndexClassifyParentCode(parentCode string) indexClassifyOpt {
	return func(args Args) {
		args["parent_code"] = parentCode
	}
}
