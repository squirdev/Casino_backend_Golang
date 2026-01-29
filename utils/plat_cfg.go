package utils

type EVOCfg struct {
	API                 string `toml:"api"`
	LaunchUrl           string `toml:"launch_url"`
	AuthToken           string `toml:"auth_token"`
	CasinoKey           string `toml:"casino_key"`
	U2AToken            string `toml:"u2a_token"`
	APIPull             string `toml:"api_pull"`
	GameHistoryApiToken string `toml:"game_history_api_token"`
}

type CQ9Cfg struct {
	API      string `toml:"api"`
	APIToken string `toml:"api_token"`
}

type PGCfg struct {
	API           string `toml:"api"`
	LaunchAPI     string `toml:"launch_api"`
	OperatorToken string `toml:"operator_token"`
	SecretKey     string `toml:"secret_key"`
	Salt          string `toml:"salt"`
	DataURL       string `toml:"data_url"`
}

type JDBCfg struct {
	API   string `toml:"api"`
	Agent string `toml:"agent"`
	Key   string `toml:"key"`
	Iv    string `toml:"iv"`
	Dc    string `toml:"dc"`
}

type PPCfg struct {
	API         string `toml:"api"`
	ApiUrl      string `toml:"api_url"`
	SecureLogin string `toml:"secure_login"`
	ProviderID  string `toml:"provider_id"`
	SecretKey   string `toml:"secret_key"`
}

type MGCfg struct {
	API      string `toml:"api"`
	Agent    string `toml:"agent"`
	ApiKey   string `toml:"api_key"`
	TokenUrl string `toml:"token_url"`
}

type AGCfg struct {
	Gi         string `toml:"gi"`
	Gci        string `toml:"gci"`
	Si         string `toml:"si"`
	Agent      string `toml:"agent"`
	Md5Key     string `toml:"md5_key"`
	DesKey     string `toml:"des_key"`
	OddType    string `toml:"oddtype"`
	Dm         string `toml:"dm"`
	AcType     string `toml:"actype"`
	DataUrl    string `toml:"data_url"`
	DataCode   string `toml:"data_code"`
	DataCAgent string `toml:"data_cagent"`
}

type JILICfg struct {
	API      string `toml:"api"`
	AgentID  string `toml:"agent_id"`
	AgentKey string `toml:"agent_key"`
}

type FACHAICfg struct {
	API      string `toml:"api"`
	AgentID  string `toml:"agent_id"`
	AgentKey string `toml:"agent_key"`
	HomeUrl  string `toml:"home_url"`
}

type YGRCfg struct {
	API      string `toml:"api"`
	Supplier string `toml:"supplier"`
}

type KingMidasCfg struct {
	APIServerURL  string `toml:"api_server_url"`
	GameServerURL string `toml:"game_server_url"`
	ClientID      string `toml:"client_id"`
	ClientSecret  string `toml:"client_secret"`
}

type YELLOWBATCfg struct {
	API   string `toml:"api"`
	Agent string `toml:"agent"`
	Key   string `toml:"key"`
	Iv    string `toml:"iv"`
	Dc    string `toml:"dc"`
}
type HACKSAWCfg struct {
	API      string `toml:"api"`
	Partner  string `toml:"partner"`
	Secret   string `toml:"secret"`
	Username string `toml:"username"`
	Password string `toml:"password"`
	LobbyUrl string `toml:"lobbyurl"`
}

type SexyCfg struct {
	API      string `toml:"api"`
	FetchApi string `toml:"fetch_api"`
	Cert     string `toml:"cert"`
	Merchant string `toml:"merchant"`
	BetLimit string `toml:"bet_limit"`
}

type HABANEROCfg struct {
	API      string `toml:"api"`
	FetchApi string `toml:"fetch_api"`
	BrandId  string `toml:"brandid"`
	Key      string `toml:"key"`
	LobbyUrl string `toml:"lobbyurl"`
}

type BNGCfg struct {
	API         string `toml:"api"`
	AptToken    string `toml:"apttoken"`
	Wl          string `toml:"wl"`
	Projectname string `toml:"projectname"`
}

type TPGCfg struct {
	API          string `toml:"api"`
	GameAPI      string `toml:"game_api"`
	OperatorId   string `toml:"operator_id"`
	MerchantName string `toml:"merchant_name"`
	BackUrl      string `toml:"back_url"`
}

type RTGCfg struct {
	BaseApi   string `toml:"base_api"`
	Key       string `toml:"key"`
	GameApi   string `toml:"game_api"`
	ReturnUrl string `toml:"return_url"`
}

type FunkyCfg struct {
	API            string `toml:"api"`
	Agent          string `toml:"agent"`
	Authentication string `toml:"authentication"`
}

type WECfg struct {
	API        string `toml:"api"`
	AppSecret  string `toml:"app_secret"`
	OperatorID string `toml:"operator_id"`
}

type GEMINICfg struct {
	API      string `toml:"api"`
	AgentID  string `toml:"agent_id"`
	AgentKey string `toml:"agent_key"`
}

type BetbyCfg struct {
	API        string `toml:"api"`
	BrandId    string `toml:"brand_id"`
	PrivateKey string `toml:"private_key"`
	PublicKey  string `toml:"public_key"`
}

type PlaytechCfg struct {
	API         string `toml:"api"`
	AdminKey    string `toml:"admin_key"`
	KioskKey    string `toml:"kiosk_key"`
	KioskPrefix string `toml:"kiosk_prefix"`
	ServerName  string `toml:"server_name"`
	LobbyUrl    string `toml:"lobbyurl"`
	DepositUrl  string `toml:"depositurl"`
}

type UUCfg struct {
	API      string `toml:"api"`
	AgentID  string `toml:"agent_id"`
	AgentKey string `toml:"agent_key"`
}

type PlaystarCfg struct {
	API      string `toml:"api"`
	HostId   string `toml:"host_id"`
	LobbyUrl string `toml:"lobbyurl"`
}

type GALAXSYSCfg struct {
	LaunchURL  string `toml:"launch_url"`
	OperatorID string `toml:"operator_id"`
	SecretKey  string `toml:"secret_key"`
}

type FastspinCfg struct {
	API          string `toml:"api"`
	MerchantCode string `toml:"merchantCode"`
	SecurityKey  string `toml:"securityKey"`
	LobbyUrl     string `toml:"lobbyurl"`
}

type PandaCfg struct {
	API    string `toml:"api"`
	Mid    string `toml:"mid"`
	Secret string `toml:"secret"`
}

type OPCfg struct {
	API      string `toml:"api"`
	AgentID  string `toml:"agent_id"`
	AgentKey string `toml:"agent_key"`
	Iv       string `toml:"iv"`
	Test     string `toml:"test"`
}

type PlatCfg_t struct {
	EVO       EVOCfg       `toml:"evo"`
	AG        AGCfg        `toml:"ag"`
	Sexy      SexyCfg      `toml:"sexy"`
	PG        PGCfg        `toml:"pg"`
	PP        PPCfg        `toml:"pp"`
	MG        MGCfg        `toml:"mg"`
	JDB       JDBCfg       `toml:"jdb"`
	CQ9       CQ9Cfg       `toml:"cq9"`
	JILI      JILICfg      `toml:"jili"`
	FC        FACHAICfg    `toml:"fachai"`
	YGR       YGRCfg       `toml:"ygr"`
	YELLOWBAT YELLOWBATCfg `toml:"yellowbat"`
	HACKSAW   HACKSAWCfg   `toml:"hacksaw"`
	HABANERO  HABANEROCfg  `toml:"habanero"`
	BNG       BNGCfg       `toml:"bng"`
	TPG       TPGCfg       `toml:"tpg"`
	RTG       RTGCfg       `toml:"rtg"`
	FUNKY     FunkyCfg     `toml:"funky"`
	WE        WECfg        `toml:"we"`
	Panda     PandaCfg     `toml:"panda"`
	GEMINI    GEMINICfg    `toml:"gemini"`
	BETBY     BetbyCfg     `toml:"betby"`
	PLAYTECH  PlaytechCfg  `toml:"playtech"`
	UU        UUCfg        `toml:"uu"`
	PLAYSTAR  PlaystarCfg  `toml:"playstar"`
	GALAXSYS  GALAXSYSCfg  `toml:"galaxsys"`
	FASTSPIN  FastspinCfg  `toml:"fastspin"`
	OP        OPCfg        `toml:"op"`
	KINGMIDAS KingMidasCfg `toml:"kingmidas"`
}
