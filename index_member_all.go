// https://tushare.pro/document/2?doc_id=335

package tushare

import "time"

// IndexMember 申万行业成分
type IndexMember struct {
	L1Code  string    // 一级行业代码
	L1Name  string    // 一级行业名称
	L2Code  string    // 二级行业代码
	L2Name  string    // 二级行业名称
	L3Code  string    // 三级行业代码
	L3Name  string    // 三级行业名称
	Code    string    // 成分股代码
	Name    string    // 成分股名称
	InDate  time.Time // 纳入日期
	OutDate time.Time // 剔除日期
}

type indexMemberAllOpt func(Args)

// IndexMemberAll 获取申万行业成分
func (cli *Client) IndexMemberAll(opts ...indexMemberAllOpt) ([]IndexMember, error) {
	args := make(Args)
	for _, o := range opts {
		o(args)
	}
	fields, data, err := cli.Call("index_member_all", args,
		[]string{"l1_code", "l1_name", "l2_code", "l2_name", "l3_code", "l3_name", "ts_code", "name", "in_date", "out_date"})
	if err != nil {
		return nil, err
	}
	var idxL1Code, idxL1Name, idxL2Code, idxL2Name, idxL3Code, idxL3Name, idxCode, idxName, idxInDate, idxOutDate int
	for i, field := range fields {
		switch field {
		case "l1_code":
			idxL1Code = i
		case "l1_name":
			idxL1Name = i
		case "l2_code":
			idxL2Code = i
		case "l2_name":
			idxL2Name = i
		case "l3_code":
			idxL3Code = i
		case "l3_name":
			idxL3Name = i
		case "ts_code":
			idxCode = i
		case "name":
			idxName = i
		case "in_date":
			idxInDate = i
		case "out_date":
			idxOutDate = i
		}
	}
	items := make([]IndexMember, len(data))
	toString := func(v any) string {
		if v == nil {
			return ""
		}
		return v.(string)
	}
	for i, item := range data {
		inDate, _ := time.ParseInLocation("20060102", toString(item[idxInDate]), time.Local)
		outDate, _ := time.ParseInLocation("20060102", toString(item[idxOutDate]), time.Local)
		items[i] = IndexMember{
			L1Code:  toString(item[idxL1Code]),
			L1Name:  toString(item[idxL1Name]),
			L2Code:  toString(item[idxL2Code]),
			L2Name:  toString(item[idxL2Name]),
			L3Code:  toString(item[idxL3Code]),
			L3Name:  toString(item[idxL3Name]),
			Code:    toString(item[idxCode]),
			Name:    toString(item[idxName]),
			InDate:  inDate,
			OutDate: outDate,
		}
	}
	return items, nil
}

// WithIndexMemberAllL1 按一级行业代码查询
func WithIndexMemberAllL1(code string) indexMemberAllOpt {
	return func(args Args) {
		args["l1_code"] = code
	}
}

// WithIndexMemberAllL2 按二级行业代码查询
func WithIndexMemberAllL2(code string) indexMemberAllOpt {
	return func(args Args) {
		args["l2_code"] = code
	}
}

// WithIndexMemberAllL3 按三级行业代码查询
func WithIndexMemberAllL3(code string) indexMemberAllOpt {
	return func(args Args) {
		args["l3_code"] = code
	}
}

// WithIndexMemberAllCode 按成分股代码查询
func WithIndexMemberAllCode(code string) indexMemberAllOpt {
	return func(args Args) {
		args["ts_code"] = code
	}
}
