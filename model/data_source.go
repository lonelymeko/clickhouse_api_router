package model

type DataSource struct {
	DsId   string `json:"dsId"`
	Params struct {
		Page int `json:"page"`
		Size int `json:"size"`
	} `json:"params"`
	ScriptName string `json:"scriptName"`
	Sql        string `json:"sql"`
}
