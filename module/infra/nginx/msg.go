package nginx

type ServerSetting struct {
	HTTPPort      int    `json:"http_port"`
	HTTPSPort     int    `json:"https_port"`
	ServerName    string `json:"server_name"`
	DefaultServer bool   `json:"default_server"`
}
