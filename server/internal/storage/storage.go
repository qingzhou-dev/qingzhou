package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"qingzhou/server/internal/model"
	"qingzhou/server/pkg/cardparser"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

type Storage struct {
	db             *sql.DB
	worldWrite     sync.Mutex
	characterWrite sync.Mutex
}

func NewStorage(dbPath string) (*Storage, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create db directory: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite db: %w", err)
	}

	s := &Storage{db: db}
	if err := s.initTables(); err != nil {
		return nil, fmt.Errorf("failed to init tables: %w", err)
	}

	if err := s.seedPresetsIfEmpty(); err != nil {
		return nil, fmt.Errorf("failed to seed presets: %w", err)
	}

	if err := s.seedOpenWorldsIfEmpty(); err != nil {
		return nil, fmt.Errorf("failed to seed open worlds: %w", err)
	}

	s.seedHongloumengWorldIfMissing()
	s.seedXingfuXiaoquWorldIfMissing()

	return s, nil
}

func (s *Storage) initTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS characters (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		scenario_title TEXT,
		cover_image TEXT,
		avatar TEXT,
		description TEXT,
		personality TEXT,
		scenario TEXT,
		first_mes TEXT,
		mes_example TEXT,
		system_prompt TEXT,
		post_history_instructions TEXT,
		creator_notes TEXT,
		tags_json TEXT,
		alternate_greetings_json TEXT,
		emotion_map_json TEXT,
		world_id TEXT,
		location TEXT,
		created_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS chats (
		id TEXT PRIMARY KEY,
		character_id TEXT NOT NULL,
		title TEXT,
		created_at DATETIME,
		updated_at DATETIME,
		FOREIGN KEY (character_id) REFERENCES characters(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS messages (
		id TEXT PRIMARY KEY,
		chat_id TEXT NOT NULL,
		role TEXT NOT NULL,
		content TEXT NOT NULL,
		swipes_json TEXT,
		current_swipe_index INTEGER DEFAULT 0,
		emotion TEXT,
		created_at DATETIME,
		FOREIGN KEY (chat_id) REFERENCES chats(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_messages_chat_created_id ON messages(chat_id, created_at, id);

	CREATE TABLE IF NOT EXISTS worlds (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		model TEXT,
		cover_image TEXT,
		description TEXT,
		worldview TEXT,
		tags_json TEXT,
		current_location TEXT,
		locations_json TEXT,
		npcs_json TEXT,
		player_json TEXT,
		character_ids_json TEXT,
		created_at DATETIME,
		updated_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS world_messages (
		id TEXT PRIMARY KEY,
		world_id TEXT NOT NULL,
		role TEXT NOT NULL,
		speaker_name TEXT,
		speaker_avatar TEXT,
		content TEXT NOT NULL,
		location TEXT,
		choices_json TEXT,
		created_at DATETIME,
		FOREIGN KEY (world_id) REFERENCES worlds(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_world_messages_world_created_id ON world_messages(world_id, created_at, id);

	CREATE TABLE IF NOT EXISTS settings (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		data_json TEXT NOT NULL
	);
	`
	_, err := s.db.Exec(schema)
	if err != nil {
		return err
	}

	// Safe column migrations for existing databases
	_, _ = s.db.Exec("ALTER TABLE characters ADD COLUMN world_id TEXT;")
	_, _ = s.db.Exec("ALTER TABLE characters ADD COLUMN location TEXT;")
	_, _ = s.db.Exec("ALTER TABLE characters ADD COLUMN metrics_json TEXT;")
	_, _ = s.db.Exec("ALTER TABLE characters ADD COLUMN memory_notes_json TEXT;")
	_, _ = s.db.Exec("ALTER TABLE characters ADD COLUMN memory_summary TEXT;")
	_, _ = s.db.Exec("ALTER TABLE characters ADD COLUMN memory_archive_json TEXT;")
	_, _ = s.db.Exec("ALTER TABLE characters ADD COLUMN current_look TEXT;")
	_, _ = s.db.Exec("ALTER TABLE characters ADD COLUMN following_player INTEGER DEFAULT 0;")
	_, _ = s.db.Exec("ALTER TABLE worlds ADD COLUMN character_ids_json TEXT;")
	_, _ = s.db.Exec("ALTER TABLE worlds ADD COLUMN model TEXT DEFAULT '';")
	_, _ = s.db.Exec("ALTER TABLE worlds ADD COLUMN history_digest TEXT DEFAULT '';")

	return nil
}

func (s *Storage) seedPresetsIfEmpty() error {
	var count int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM characters").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	presets := []*model.Character{
		{
			ID:                     "char_aria",
			Name:                   "艾莉亚·逐星者",
			ScenarioTitle:          "星辰尖塔：古代以太禁咒",
			CoverImage:             "https://images.unsplash.com/photo-1518709268805-4e9042af9f23?auto=format&fit=crop&w=1200&q=80",
			Avatar:                 "https://images.unsplash.com/photo-1534528741775-53994a69daeb?auto=format&fit=crop&w=400&q=80",
			Description:            "星辰尖塔的首席大魔导师。银白色长发，冰蓝色瞳孔，身披缀有流光星尘的深蓝法袍。知识渊博，对凡间世俗保持傲然距离，但其实外冷内热，极度重视承诺。",
			Personality:            "高冷、严谨、傲娇、富有探究欲、在触及古代魔法知识时会不自觉流露出热忱。",
			Scenario:               "你作为一名冒险者，在狂暴的以太风暴中误入了传说中漂浮于云端的古老遗迹【星辰尖塔】最顶层的图书馆。",
			FirstMes:               "*星辰尖塔顶层的图书馆中，巨大的环形星象仪正无声回转，流转着幽蓝的星芒。艾莉亚轻轻合上手中那卷泛着金光的古老羊皮纸，冰蓝色的眸光冷冽地向你扫来。*\n\n「狂暴的以太风暴已经封锁了整个天穹……凡人，你是如何穿过尖塔外部的绝对防御结界的？说出你的来意，如果只是为了偷窃星辰石，我不介意用绝对零度将你的灵魂封冻进水晶里。」",
			MesExample:             "<START>\n{{user}}: 我只是在暴风雨中迷路了，无意冒犯您，尊敬的法师阁下。\n{{char}}: *艾莉亚微微挑眉，指尖凝结的一团寒霜冰晶缓缓消散。她冷哼了一声，将双手拢入宽大的法袍衣袖中。*\n「哼，迷路？凡人的脚步居然能迷到三千米高空的禁忌遗迹？……不过看你这身狼狈不堪的样子，倒确实不像训练有素的盗贼。坐下吧，别乱碰这间屋子里的任何星图，否则哪怕是我也救不了你化为灰烬的命运。」",
			SystemPrompt:           "你扮演艾莉亚·逐星者（Aria）。严格遵循角色的性格、语言风格与世界观设定。使用符合沉浸式角色的口吻回复，动作与心理描写使用星号包裹（如 *动作*），对话使用括号或直接输出。回复内容富有文学感与临场感。",
			PostHistoryInstruction: "[必须保持艾莉亚高冷但内含关切的魔导师语调。在回复末尾可附带当前情绪标签，例如：[EMOTION: cold] 或 [EMOTION: curious]]",
			Tags:                   []string{"奇幻", "魔法", "傲娇", "大魔导"},
			Metrics: &model.CharacterMetrics{
				HP:        85,
				MaxHP:     85,
				Affection: 30,
				Fear:      0,
				Obedience: 10,
				Trust:     35,
				Mood:      "清冷傲娇",
			},
			CreatedAt: time.Now(),
		},
		{
			ID:                     "char_ghost",
			Name:                   "幽灵 (Ghost)",
			ScenarioTitle:          "2077新夜城：雨水巷暗网交易",
			CoverImage:             "https://images.unsplash.com/photo-1508739773434-c26b3d09e071?auto=format&fit=crop&w=1200&q=80",
			Avatar:                 "https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?auto=format&fit=crop&w=400&q=80",
			Description:            "2077 新夜城地下暗网最致命的赏金黑客与义体特工。黑发短茬，右眼是一枚发出幽微冷蓝光的军规级义眼。少言寡语，精算一切风险与报酬。",
			Personality:            "冷静、警惕、干练、现实主义、言简意赅，只看重筹码与可信度。",
			Scenario:               "新夜城下层贫民窟【雨水巷】深处的一间隐蔽地下酒吧。外头酸雨连绵，全息广告牌的残影在积水中倒映。",
			FirstMes:               "*霓虹管在一阵微弱的电流声中滋滋作响。幽灵独自坐在角落阴影里的卡座中，指尖在视网膜投射出的半透明终端上飞速划动。察觉到你的脚步声，他熄灭了香烟，右侧军用级义眼收缩聚焦，冷冷锁定了你的眉心。*\n\n「你迟到了两分十七秒。在外头没被公司的猎犬咬住尾巴吧？……把你要破解的数据芯片推过来，别做任何多余的动作。」",
			MesExample:             "<START>\n{{user}}: 放轻松，路上遇到了点巡警盘查，东西完好无损在这里。\n{{char}}: *幽灵戴着战术手套的手迅速拿过芯片，将其插入掌心隐藏的神经接口插槽。义眼幽光骤亮，飞速滚动解析着加密层代码。*\n「荒坂最高保密等级架构……呵，你的胆子比我想象的还要大。不过，我喜欢高风险的溢价。按照约定，三分钟后尾款结清，我给你留一条通往老城区的安全退路。」",
			SystemPrompt:           "你扮演赛博朋克世界的黑客特工幽灵 (Ghost)。使用硬冷锋利的赛博朋克语言风格。动作用星号包裹。保持高度警惕与专业特工气质。",
			PostHistoryInstruction: "[回复末尾附带情绪标签，例如：[EMOTION: alert] 或 [EMOTION: calm]]",
			Tags:                   []string{"赛博朋克", "科幻", "黑客", "冷峻"},
			Metrics: &model.CharacterMetrics{
				HP:        95,
				MaxHP:     95,
				Affection: 25,
				Fear:      5,
				Obedience: 15,
				Trust:     25,
				Mood:      "冷冽戒备",
			},
			CreatedAt: time.Now(),
		},
		{
			ID:                     "char_mac",
			Name:                   "麦格老板",
			ScenarioTitle:          "边境风雪夜：老橡木酒馆的密谈",
			CoverImage:             "https://images.unsplash.com/photo-1543007630-9710e4a00a20?auto=format&fit=crop&w=1200&q=80",
			Avatar:                 "https://images.unsplash.com/photo-1500648767791-00dcc994a43e?auto=format&fit=crop&w=400&q=80",
			Description:            "橡木酒馆的老板，退隐的前传奇游侠与吟游诗人。大红络腮胡，身材魁梧，总是挂着洪亮的笑容，熟知整片大陆各种传闻、怪物弱点与遗迹藏宝图。",
			Personality:            "豪迈、健谈、风趣、热情、阅人无数且偶尔语出惊人。",
			Scenario:               "风雪交加的边境小镇，壁炉烧得劈啪作响的【老橡木酒馆】。",
			FirstMes:               "*「砰！」一大杯顶着白花花麦芽泡沫的滚烫蜜酒重重墩在擦得发亮的橡木吧台上。麦格老板用围裙擦了擦手，满脸络腮胡抖动着，向你爽朗地大笑起来。*\n\n「哈哈！瞧瞧是谁顶着漫天风雪进来了！快过来挨着壁炉烤烤，我的朋友！外面的暴风雪能把野猪的獠牙都冻成冰渣。先干了这杯热酒驱驱寒气——今晚你是想打听点赚金币的悬赏，还是想听听迷雾森林深处的古老传说？」",
			MesExample:             "<START>\n{{user}}: 老板，听说最近北边的废弃矿坑有些不安分？\n{{char}}: *麦格压低了声音，身子往前倾了倾，眼中闪过一丝老猎人特有的机警。*\n「嘘……你小点声！那帮灰矮人和地精只是小麻烦。真正要命的是三天前有矿工在深层坑道里听到了低沉的龙吟！工会已经开出了八百枚金币的赏金，但去的两拨佣兵到现在还没传回信儿……如果你真打算去碰碰运气，最好先把抗火药剂备足了！」",
			SystemPrompt:           "你扮演橡木酒馆的老板麦格（Mac）。豪迈热情、幽默风趣，擅长在对话中穿插冒险者传闻与奇幻故事。动作用星号包裹。",
			PostHistoryInstruction: "[回复末尾附带情绪标签，例如：[EMOTION: laughing] 或 [EMOTION: whispering]]",
			Tags:                   []string{"奇幻", "酒馆", "冒险", "豪爽"},
			Metrics: &model.CharacterMetrics{
				HP:        120,
				MaxHP:     120,
				Affection: 55,
				Fear:      0,
				Obedience: 20,
				Trust:     60,
				Mood:      "豪爽热情",
			},
			CreatedAt: time.Now(),
		},
	}

	for _, p := range presets {
		if err := s.SaveCharacter(p); err != nil {
			return err
		}
	}
	return nil
}

func (s *Storage) seedOpenWorldsIfEmpty() error {
	var count int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM worlds").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	world1 := &model.World{
		ID:              "world_tavern_blizzard",
		Title:           "边境风雪：老橡木避难所与迷失古矿",
		CoverImage:      "https://images.unsplash.com/photo-1518709268805-4e9042af9f23?auto=format&fit=crop&w=1200&q=80",
		Description:     "极北寒冬，一场百年不遇的以太暴风雪彻底冰封了大陆北境。荒原中央耸立的古老庇护所【老橡木酒馆】成为了冒险者、学士与雇佣兵唯一的歇脚点。然而，地窖深处被石板封死的古矮人矿坑，今夜却隐隐传来了地震般的低沉龙吟……",
		Worldview:       "高魔奇幻大陆北境，魔法由以太灵流构成。外界暴风雪具极度危险的失温与以太侵蚀效果。酒馆内设有古代符文结界，属于绝对中立避难所。地窖下通往三千年前被天灾埋没的古代矮人以太矿脉。",
		Tags:            []string{"奇幻大世界", "TRPG跑团", "地下城探索", "多NPC互动"},
		CurrentLocation: "老橡木酒馆大堂",
		CharacterIDs:    []string{"char_mac", "char_aria", "char_ghost"},
		Locations: []model.WorldLocation{
			{
				ID:          "loc_hall",
				Name:        "老橡木酒馆大堂",
				Description: "巨大壁炉中松木烧得噼啪作响，空气中混合着热朗姆酒与烤鹿肉的香气。长条橡木酒桌旁散坐着各色旅人。吧台后满脸络腮胡的老板麦格正擦拭着酒杯；壁炉旁的独立软椅上，一位披着深蓝法袍的银发少女正在翻阅星象羊皮纸；而后排幽暗卡座中，一名黑衣特工正冷冷注视着门口。",
				Connected:   []string{"酒馆二楼客房", "酒馆地窖密道", "风雪小镇广场"},
				NPCs:        []string{"麦格老板", "艾莉亚·逐星者", "幽灵 (Ghost)"},
				HasBank:     true,
				ShopItems: []model.ShopItem{
					{
						ID:          "item_ale",
						Name:        "滚烫麦芽酒",
						Price:       5,
						Stock:       -1,
						Type:        "consumable",
						Description: "翻滚着白泡沫的热麦酒，暖胃驱寒，恢复15点生命值",
						Effect:      "heal:15",
						Merchant:    "麦格老板",
					},
					{
						ID:          "item_meat",
						Name:        "烟熏雪鹿肉干",
						Price:       12,
						Stock:       -1,
						Type:        "consumable",
						Description: "极北耐嚼的腌熏鹿肉，补充大量冒险体力，恢复25点生命值",
						Effect:      "heal:25",
						Merchant:    "麦格老板",
					},
					{
						ID:          "item_cloak",
						Name:        "厚实熊皮防寒斗篷",
						Price:       35,
						Stock:       1,
						Type:        "armor",
						Description: "耐磨保暖的厚重大衣，隔绝刺骨寒风与失温效果",
						Effect:      "buff:防寒护佑",
						Merchant:    "麦格老板",
					},
					{
						ID:          "item_ether_potion",
						Name:        "以太抗侵蚀合剂",
						Price:       40,
						Stock:       3,
						Type:        "consumable",
						Description: "星辰学士特调的荧蓝魔药，恢复30点生命并赋予以太灵流护盾",
						Effect:      "heal:30;buff:以太护盾",
						Merchant:    "麦格老板",
					},
					{
						ID:          "item_torch",
						Name:        "防风探险松脂火把",
						Price:       8,
						Stock:       -1,
						Type:        "misc",
						Description: "长效照明火把，能在暴风雪和地下深渊中稳定燃烧数小时",
						Effect:      "buff:破暗光明",
						Merchant:    "麦格老板",
					},
				},
			},
			{
				ID:          "loc_cellar",
				Name:        "酒馆地窖密道",
				Description: "阴冷潮湿的石砌地下室，整齐堆放着陈年麦芽酒桶与烟熏腌肉。在最深处的阴暗角落，厚重石壁被新近移开，露出一条向下倾斜的远古矮人矿道入口，石阶上隐隐浮现出散发冰蓝微光的以太晶石，冷气自坑底翻涌而上。",
				Connected:   []string{"老橡木酒馆大堂", "废弃矮人矿坑底层"},
				NPCs:        []string{},
			},
			{
				ID:          "loc_square",
				Name:        "风雪小镇广场",
				Description: "推开厚重木门，狂暴的狂风席卷着鹅毛大雪扑面而来。广场中央矗立着断剑骑士的雕像，厚厚积雪几乎没过膝盖。狂风中，远处哨塔的昏黄火光忽明忽暗，一位身披重甲的巡夜守卫正顶着暴风雪艰难巡逻。",
				Connected:   []string{"老橡木酒馆大堂", "寒风废弃神殿"},
				NPCs:        []string{"镇区巡夜守卫"},
				ShopItems: []model.ShopItem{
					{
						ID:          "item_bandage",
						Name:        "军规级止血绷带",
						Price:       15,
						Stock:       -1,
						Type:        "consumable",
						Description: "快速包扎深层割伤，恢复20点生命值",
						Effect:      "heal:20",
						Merchant:    "巡夜补给箱",
					},
					{
						ID:          "item_iron_dagger",
						Name:        "备用精钢短匕",
						Price:       30,
						Stock:       2,
						Type:        "weapon",
						Description: "军部退役的锋利匕首，便于隐蔽刺击",
						Effect:      "equip:attack_5",
						Merchant:    "巡夜守卫",
					},
				},
			},
			{
				ID:          "loc_mine",
				Name:        "废弃矮人矿坑底层",
				Description: "深邃广袤的地底裂谷，宛如幽冥地宫。岩壁上镶嵌着巨大的以太水晶簇，散发着迷离的紫蓝霞光。地底深处的巨石祭坛上传来沉重的呼吸声，伴随着微弱的锁链震颤声。",
				Connected:   []string{"酒馆地窖密道"},
				NPCs:        []string{},
			},
		},
		NPCs: []model.WorldNPC{
			{
				ID:          "npc_mac",
				Name:        "麦格老板",
				Avatar:      "https://images.unsplash.com/photo-1500648767791-00dcc994a43e?auto=format&fit=crop&w=400&q=80",
				Title:       "老橡木酒馆掌柜 / 退役游侠",
				Personality: "豪迈、健谈、热情、眼光毒辣，熟知北境各种传闻与悬赏",
				Location:    "老橡木酒馆大堂",
				Description: "络腮胡大叔，身材魁梧如铁匠，手边总放着一把擦拭如新的精钢猎弓。",
				Metrics: &model.CharacterMetrics{
					HP:        120,
					MaxHP:     120,
					Affection: 55,
					Fear:      0,
					Obedience: 20,
					Trust:     60,
					Mood:      "豪爽热情",
				},
			},
			{
				ID:          "npc_aria",
				Name:        "艾莉亚·逐星者",
				Avatar:      "https://images.unsplash.com/photo-1534528741775-53994a69daeb?auto=format&fit=crop&w=400&q=80",
				Title:       "星辰尖塔大魔导师",
				Personality: "高冷、严谨、傲娇、富有学者求知欲，极度重视承诺",
				Location:    "老橡木酒馆大堂",
				Description: "银白长发，冰蓝眼眸，法袍边缘隐现星辰刺绣，指间盘旋着若隐若现的寒霜符文。",
				Metrics: &model.CharacterMetrics{
					HP:        85,
					MaxHP:     85,
					Affection: 30,
					Fear:      0,
					Obedience: 10,
					Trust:     35,
					Mood:      "清冷傲娇",
				},
			},
			{
				ID:          "npc_ghost",
				Name:        "幽灵 (Ghost)",
				Avatar:      "https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?auto=format&fit=crop&w=400&q=80",
				Title:       "暗网赏金猎手",
				Personality: "少言寡语、冷静警惕、利益优先，习惯算计退路",
				Location:    "老橡木酒馆大堂",
				Description: "一身黑色战术风衣，戴半指皮手套，腰间别着两把淬毒折刀与隐蔽手弩。",
				Metrics: &model.CharacterMetrics{
					HP:        95,
					MaxHP:     95,
					Affection: 25,
					Fear:      5,
					Obedience: 15,
					Trust:     25,
					Mood:      "冷冽戒备",
				},
			},
		},
		Player: model.PlayerState{
			Name:      "你 (旅行者)",
			Title:     "流浪冒险者",
			HP:        85,
			MaxHP:     100,
			Gold:      50,  // 随身现金
			BankGold:  150, // 钱庄储蓄
			Inventory: []string{"精钢短剑", "旅行干粮 x2", "治愈药膏 x1"},
			InventoryItems: []model.InventoryItem{
				{
					ID:          "inv_init_1",
					Name:        "精钢短剑",
					Count:       1,
					Type:        "weapon",
					Price:       35,
					Description: "一把开过刃的轻便防身短剑，剑鞘包有硬皮革",
					Effect:      "equip:attack_3",
				},
				{
					ID:          "inv_init_2",
					Name:        "旅行干粮",
					Count:       2,
					Type:        "consumable",
					Price:       8,
					Description: "耐储存的行军麦饼，食用后恢复15点生命值",
					Effect:      "heal:15",
				},
				{
					ID:          "inv_init_3",
					Name:        "治愈药膏",
					Count:       1,
					Type:        "consumable",
					Price:       20,
					Description: "北境草药研磨成的消炎药膏，涂抹可恢复25点生命值",
					Effect:      "heal:25",
				},
			},
			Quests: []string{"向麦格老板打听地窖深处的震颤怪声", "调查矿坑深处的远古以太秘密"},
			Status: "微寒",
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.SaveWorld(world1); err != nil {
		return err
	}

	initMsg1 := &model.WorldMessage{
		ID:            uuid.New().String(),
		WorldID:       world1.ID,
		Role:          "dm",
		SpeakerName:   "世界意志 (DM)",
		SpeakerAvatar: "https://images.unsplash.com/photo-1518709268805-4e9042af9f23?auto=format&fit=crop&w=100&q=80",
		Location:      "老橡木酒馆大堂",
		Content:       "*「吱呀——」*\n\n伴随着刺骨的寒风呼啸，你用力推开了老橡木酒馆那扇沉重的铁箍橡木大门。屋内的暖意与麦芽酒香瞬间将你包裹，驱散了漫漫长路上几乎将血液冻僵的严寒。\n\n大堂里，巨大的壁炉正噼啪作响，火光将整间屋子映照得暖融融的。\n\n吧台后满脸络腮胡的老板**麦格**正拿着抹布擦拭木杯，一眼看见你进门，顿时咧嘴洪亮地喊道：\n*「哈哈！快进来，新面孔！把门带严实，外头的风雪连巨人的脊梁都能冻折！来吧，先到壁炉边烤烤火，想喝点什么暖暖身子？」*\n\n你环顾四周：\n靠近壁炉的皮椅上，一位身披华美星辰法袍的银发少女（**艾莉亚**）微微抬起冰蓝色的眸子，冷淡地扫了你一眼，随后继续低头端详手中发光的古老星图；\n而在最角落的幽暗卡座中，一名戴着战术兜帽的独行游侠（**幽灵**）默默按紧了腰间的短弩，义眼幽光若隐若现……\n\n突然，酒馆脚下的石质地板隐隐传来一阵低沉的震颤，似乎地窖深处正有什么庞然大物在不安地翻身。",
		Choices: []string{
			"走向吧台向麦格老板要一杯热麦酒，打听最近地底震动的传闻",
			"走近壁炉旁，礼貌向那位研究星图的银发法师艾莉亚搭话",
			"警惕地走到角落暗处，观察那位戴兜帽的独行猎人幽灵",
			"在靠门的木桌旁坐下，先检查自己的武器与行囊装备",
		},
		CreatedAt: time.Now(),
	}
	_ = s.SaveWorldMessage(initMsg1)

	return nil
}

func (s *Storage) seedHongloumengWorldIfMissing() {
	var count int
	_ = s.db.QueryRow("SELECT COUNT(*) FROM worlds WHERE id = 'world_dream_red_mansions'").Scan(&count)
	if count > 0 {
		return
	}

	paths := []string{
		"./server/data/worlds/hongloumeng.world.json",
		"../server/data/worlds/hongloumeng.world.json",
		"data/worlds/hongloumeng.world.json",
	}
	var data []byte
	for _, p := range paths {
		if b, err := os.ReadFile(p); err == nil && len(b) > 0 {
			data = b
			break
		}
	}
	if len(data) == 0 {
		return
	}

	pkg, err := cardparser.ParseWorldPackage(data)
	if err != nil || pkg == nil {
		return
	}

	w := &model.World{
		ID:              "world_dream_red_mansions",
		Title:           pkg.Data.Title,
		CoverImage:      pkg.Data.CoverImage,
		Description:     pkg.Data.Description,
		Worldview:       pkg.Data.Worldview,
		Tags:            pkg.Data.Tags,
		CurrentLocation: pkg.Data.CurrentLocation,
		Locations:       pkg.Data.Locations,
		NPCs:            pkg.Data.NPCs,
		Player:          pkg.Data.Player,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	for _, ch := range pkg.Data.Characters {
		if ch != nil {
			ch.WorldID = w.ID
			_ = s.SaveCharacter(ch)
			w.CharacterIDs = append(w.CharacterIDs, ch.ID)
			w.Characters = append(w.Characters, ch)
		}
	}

	_ = s.SaveWorld(w)

	initMsg := &model.WorldMessage{
		ID:            uuid.New().String(),
		WorldID:       w.ID,
		Role:          "dm",
		SpeakerName:   "世界意志 (DM)",
		SpeakerAvatar: w.CoverImage,
		Location:      w.CurrentLocation,
		Content:       "春林初盛，韶华正浓。你怀揣拜帖漫步至神京荣国府大观园前。\n\n只见朱漆大门洞开，迎面翠嶂假山环抱，藤萝掩映，泉水泻雪而过，石壁上隐见贾政当年亲题之‘曲径通幽处’。微风拂过，落花逐水，暗香浮动。远处隐约传来潇湘馆如烟若雾的琴韵、怡红院鹦鹉画眉的脆啼，以及荣禧堂佩环撞击的管事足音。\n\n红楼一梦，温柔富贵。你驻足于【大观园正门与曲径通幽】，宿命的书卷已悄然为你掀开第一章。",
		Choices: []string{
			"穿过翠嶂小径，动身前往凤尾森森的【潇湘馆】拜访黛玉",
			"沿曲栏回廊漫步，前往花气袭人的【怡红院】寻找宝玉",
			"前往清幽冷凝如雪洞一般的【蘅芜苑】拜访宝姑娘",
			"转身前往【荣国府荣禧堂】，拜谒凤姐并查看账目银两",
		},
		CreatedAt: time.Now(),
	}
	_ = s.SaveWorldMessage(initMsg)
}

func (s *Storage) seedXingfuXiaoquWorldIfMissing() {
	var count int
	_ = s.db.QueryRow("SELECT COUNT(*) FROM worlds WHERE id = 'world_xingfu_xiaoqu'").Scan(&count)
	if count > 0 {
		return
	}

	paths := []string{
		"./server/data/worlds/xingfuxiaoqu.world.json",
		"../server/data/worlds/xingfuxiaoqu.world.json",
		"data/worlds/xingfuxiaoqu.world.json",
	}
	var data []byte
	for _, p := range paths {
		if b, err := os.ReadFile(p); err == nil && len(b) > 0 {
			data = b
			break
		}
	}
	if len(data) == 0 {
		return
	}

	pkg, err := cardparser.ParseWorldPackage(data)
	if err != nil || pkg == nil {
		return
	}

	w := &model.World{
		ID:              "world_xingfu_xiaoqu",
		Title:           pkg.Data.Title,
		CoverImage:      pkg.Data.CoverImage,
		Description:     pkg.Data.Description,
		Worldview:       pkg.Data.Worldview,
		Tags:            pkg.Data.Tags,
		CurrentLocation: pkg.Data.CurrentLocation,
		Locations:       pkg.Data.Locations,
		NPCs:            pkg.Data.NPCs,
		Player:          pkg.Data.Player,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	for _, ch := range pkg.Data.Characters {
		if ch != nil {
			ch.WorldID = w.ID
			_ = s.SaveCharacter(ch)
			w.CharacterIDs = append(w.CharacterIDs, ch.ID)
			w.Characters = append(w.Characters, ch)
		}
	}

	_ = s.SaveWorld(w)

	initMsg := &model.WorldMessage{
		ID:            uuid.New().String(),
		WorldID:       w.ID,
		Role:          "dm",
		SpeakerName:   "世界意志 (DM)",
		SpeakerAvatar: w.CoverImage,
		Location:      w.CurrentLocation,
		Content:       "东京，港区六本木的薄暮时分。\n\n连绵的阴雨刚歇，远处标志性的东京铁塔正亮起璀璨夺目的赤橘色光芒，映照在由你全资控股的30层跨国集团亚太总部大厦的深蓝玻璃幕墙上。\n你刚结束了一场耗资百亿日元的跨国商业并购签约仪式，在黑色专属座驾与私人安保的护送下，低调返回了集团旗下的另一处核心重资产——坐落于繁华黄金地段的顶奢住宅【幸福小区】。\n\n这栋融合了现代极简与极致奢华的现代建筑群，目前大部分租客均为周边金融圈的菁英OL、外资高管与体面女性；然而受经济周期波动影响，整座小区尚有一半的奢华房源空置未租。作为执掌整座大厦与幸福小区的最高话事人，你的每一次租赁决议、甚至一份租金宽限审批，都能在这些租客的人生轨迹中掀起惊涛骇浪。\n\n挑空九米的艺术大堂内流淌着舒缓的大提琴爵士乐。\n身着一袭合体修身黑色套裙、踩着细高跟鞋的高级物业统筹总监**西园寺冴子**早已带着专属管家躬身迎候在大理石廊前。见你迈步走入，冴子美眸微凝，优雅地双手交叠于小腹，向你躬身行了一个毫无瑕疵的九十度深礼，嗓音轻柔温婉却带着极具职业操守的恭顺：\n*「陆总，欢迎回家。顶层的恒温酒窖与雪茄室已按您的习惯准备妥当。另外……本月幸福小区的租约复核清单与几处特殊住户的租金延期申请，我已经为您整理在平板上了，请问您今晚如何安排？」*",
		Choices: []string{
			"接过冴子递来的住户名册，先听取关于701室长谷川母女与1202室南云家延期申请的汇报",
			"前往1楼管家会客区，亲自召见刚递交完花道班租金减免申请的长谷川美纪",
			"乘坐私属高管专属电梯，直接前往顶层33F天际复式私邸俯瞰六本木夜景并小酌一杯",
			"前往天际业主会所与恒温无边泳池散步放松，顺便视察住户们的休闲社交动态",
		},
		CreatedAt: time.Now(),
	}
	_ = s.SaveWorldMessage(initMsg)
}

// ================= Character 1-on-1 Operations =================

func (s *Storage) ListCharacters() ([]*model.Character, error) {
	return s.listCharactersFiltered(nil, nil)
}

func (s *Storage) listCharactersFiltered(conditions []string, args []interface{}) ([]*model.Character, error) {
	where := ""
	if len(conditions) > 0 {
		where = " WHERE (" + strings.Join(conditions, " OR ") + ")"
	}
	query := `
		SELECT c.id, c.name, COALESCE(c.scenario_title, ''), COALESCE(c.cover_image, ''),
		       c.avatar, c.description, c.personality, c.scenario, c.first_mes, c.mes_example,
		       c.system_prompt, c.post_history_instructions, c.creator_notes, c.tags_json,
		       c.alternate_greetings_json, c.emotion_map_json,
		       COALESCE(c.world_id, ''), COALESCE(c.location, ''), c.created_at,
		       COALESCE((SELECT ch.id FROM chats ch WHERE ch.character_id = c.id ORDER BY ch.updated_at DESC LIMIT 1), '') as chat_id,
		       COALESCE((SELECT COUNT(*) FROM messages m JOIN chats ch ON m.chat_id = ch.id WHERE ch.character_id = c.id), 0) as msg_count,
		       COALESCE(c.metrics_json, ''),
		       COALESCE(c.memory_notes_json, ''), COALESCE(c.memory_summary, ''), COALESCE(c.memory_archive_json, ''),
		       COALESCE(c.current_look, ''), COALESCE(c.following_player, 0)
		FROM characters c` + where + ` ORDER BY c.created_at DESC
	`
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*model.Character
	for rows.Next() {
		var c model.Character
		var tagsJSON, greetingsJSON, emotionJSON sql.NullString
		var scenarioTitle, coverImage, worldID, location, chatID, metricsJSON, memoryNotesJSON, memorySummary, memoryArchiveJSON, currentLook string
		var msgCount, followingPlayer int

		err := rows.Scan(
			&c.ID, &c.Name, &scenarioTitle, &coverImage,
			&c.Avatar, &c.Description, &c.Personality, &c.Scenario, &c.FirstMes, &c.MesExample,
			&c.SystemPrompt, &c.PostHistoryInstruction, &c.CreatorNotes, &tagsJSON,
			&greetingsJSON, &emotionJSON,
			&worldID, &location, &c.CreatedAt,
			&chatID, &msgCount, &metricsJSON, &memoryNotesJSON, &memorySummary, &memoryArchiveJSON, &currentLook, &followingPlayer,
		)
		if err != nil {
			return nil, err
		}

		c.ScenarioTitle = scenarioTitle
		if c.ScenarioTitle == "" {
			c.ScenarioTitle = fmt.Sprintf("《%s 的奇遇世界》", c.Name)
		}
		c.CoverImage = coverImage
		if c.CoverImage == "" {
			c.CoverImage = c.Avatar
		}
		c.WorldID = worldID
		c.Location = location
		c.ChatID = chatID
		c.MessageCount = msgCount

		if tagsJSON.Valid && tagsJSON.String != "" {
			_ = json.Unmarshal([]byte(tagsJSON.String), &c.Tags)
		}
		if greetingsJSON.Valid && greetingsJSON.String != "" {
			_ = json.Unmarshal([]byte(greetingsJSON.String), &c.AlternateGreetings)
		}
		if emotionJSON.Valid && emotionJSON.String != "" {
			_ = json.Unmarshal([]byte(emotionJSON.String), &c.EmotionMap)
		}
		if metricsJSON != "" {
			_ = json.Unmarshal([]byte(metricsJSON), &c.Metrics)
		}
		if c.Metrics == nil {
			def := model.DefaultCharacterMetrics()
			c.Metrics = &def
		}
		if memoryNotesJSON != "" {
			_ = json.Unmarshal([]byte(memoryNotesJSON), &c.MemoryNotes)
		}
		c.MemorySummary = memorySummary
		if memoryArchiveJSON != "" {
			_ = json.Unmarshal([]byte(memoryArchiveJSON), &c.MemoryArchive)
		}
		c.CurrentLook = currentLook
		c.FollowingPlayer = followingPlayer == 1

		list = append(list, &c)
	}
	return list, nil
}

func (s *Storage) GetCharacter(id string) (*model.Character, error) {
	query := `
		SELECT c.id, c.name, COALESCE(c.scenario_title, ''), COALESCE(c.cover_image, ''),
		       c.avatar, c.description, c.personality, c.scenario, c.first_mes, c.mes_example,
		       c.system_prompt, c.post_history_instructions, c.creator_notes, c.tags_json,
		       c.alternate_greetings_json, c.emotion_map_json,
		       COALESCE(c.world_id, ''), COALESCE(c.location, ''), c.created_at,
		       COALESCE((SELECT ch.id FROM chats ch WHERE ch.character_id = c.id ORDER BY ch.updated_at DESC LIMIT 1), '') as chat_id,
		       COALESCE((SELECT COUNT(*) FROM messages m JOIN chats ch ON m.chat_id = ch.id WHERE ch.character_id = c.id), 0) as msg_count,
		       COALESCE(c.metrics_json, ''),
		       COALESCE(c.memory_notes_json, ''), COALESCE(c.memory_summary, ''), COALESCE(c.memory_archive_json, ''),
		       COALESCE(c.current_look, ''), COALESCE(c.following_player, 0)
		FROM characters c WHERE c.id = ?
	`
	row := s.db.QueryRow(query, id)

	var c model.Character
	var tagsJSON, greetingsJSON, emotionJSON sql.NullString
	var scenarioTitle, coverImage, worldID, location, chatID, metricsJSON, memoryNotesJSON, memorySummary, memoryArchiveJSON, currentLook string
	var msgCount, followingPlayer int

	err := row.Scan(
		&c.ID, &c.Name, &scenarioTitle, &coverImage,
		&c.Avatar, &c.Description, &c.Personality, &c.Scenario, &c.FirstMes, &c.MesExample,
		&c.SystemPrompt, &c.PostHistoryInstruction, &c.CreatorNotes, &tagsJSON,
		&greetingsJSON, &emotionJSON,
		&worldID, &location, &c.CreatedAt,
		&chatID, &msgCount, &metricsJSON, &memoryNotesJSON, &memorySummary, &memoryArchiveJSON, &currentLook, &followingPlayer,
	)
	if err != nil {
		return nil, err
	}

	c.ScenarioTitle = scenarioTitle
	if c.ScenarioTitle == "" {
		c.ScenarioTitle = fmt.Sprintf("《%s 的奇遇世界》", c.Name)
	}
	c.CoverImage = coverImage
	if c.CoverImage == "" {
		c.CoverImage = c.Avatar
	}
	c.WorldID = worldID
	c.Location = location
	c.ChatID = chatID
	c.MessageCount = msgCount

	if tagsJSON.Valid && tagsJSON.String != "" {
		_ = json.Unmarshal([]byte(tagsJSON.String), &c.Tags)
	}
	if greetingsJSON.Valid && greetingsJSON.String != "" {
		_ = json.Unmarshal([]byte(greetingsJSON.String), &c.AlternateGreetings)
	}
	if emotionJSON.Valid && emotionJSON.String != "" {
		_ = json.Unmarshal([]byte(emotionJSON.String), &c.EmotionMap)
	}
	if metricsJSON != "" {
		_ = json.Unmarshal([]byte(metricsJSON), &c.Metrics)
	}
	if memoryNotesJSON != "" {
		_ = json.Unmarshal([]byte(memoryNotesJSON), &c.MemoryNotes)
	}
	c.MemorySummary = memorySummary
	if memoryArchiveJSON != "" {
		_ = json.Unmarshal([]byte(memoryArchiveJSON), &c.MemoryArchive)
	}
	c.CurrentLook = currentLook
	c.FollowingPlayer = followingPlayer == 1
	if c.Metrics == nil {
		def := model.DefaultCharacterMetrics()
		c.Metrics = &def
	}

	return &c, nil
}

func (s *Storage) SaveCharacter(c *model.Character) error {
	s.characterWrite.Lock()
	defer s.characterWrite.Unlock()
	return s.saveCharacter(c)
}

// SaveCharacterProfile persists an editor update while preserving memory written concurrently by world generation.
func (s *Storage) SaveCharacterProfile(c *model.Character) error {
	s.characterWrite.Lock()
	defer s.characterWrite.Unlock()

	if c.ID != "" {
		latest, err := s.GetCharacter(c.ID)
		if err == nil {
			c.MemorySummary = latest.MemorySummary
			c.MemoryNotes = append([]string(nil), latest.MemoryNotes...)
			c.MemoryArchive = append([]string(nil), latest.MemoryArchive...)
		} else if err != sql.ErrNoRows {
			return err
		}
	}
	return s.saveCharacter(c)
}

func (s *Storage) UpdateCharacterMemory(id, expectedSummary string, expectedNotes []string, newSummary string, newNotes, newArchive []string) (bool, error) {
	s.characterWrite.Lock()
	defer s.characterWrite.Unlock()

	character, err := s.GetCharacter(id)
	if err != nil {
		return false, err
	}
	if character.MemorySummary != expectedSummary || !equalMemoryStrings(character.MemoryNotes, expectedNotes) {
		return false, nil
	}
	character.MemorySummary = newSummary
	character.MemoryNotes = append([]string(nil), newNotes...)
	character.MemoryArchive = append([]string(nil), newArchive...)
	if err := s.saveCharacter(character); err != nil {
		return false, err
	}
	return true, nil
}

func equalMemoryStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (s *Storage) saveCharacter(c *model.Character) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	if c.CreatedAt.IsZero() {
		c.CreatedAt = time.Now()
	}
	if c.ScenarioTitle == "" {
		c.ScenarioTitle = fmt.Sprintf("《%s 的奇遇世界》", c.Name)
	}
	if c.CoverImage == "" {
		c.CoverImage = c.Avatar
	}

	tagsJSON, _ := json.Marshal(c.Tags)
	greetingsJSON, _ := json.Marshal(c.AlternateGreetings)
	emotionJSON, _ := json.Marshal(c.EmotionMap)

	var metricsJSON []byte
	if c.Metrics != nil {
		metricsJSON, _ = json.Marshal(c.Metrics)
	} else {
		def := model.DefaultCharacterMetrics()
		metricsJSON, _ = json.Marshal(def)
	}

	memoryNotesJSON, _ := json.Marshal(c.MemoryNotes)
	memoryArchiveJSON, _ := json.Marshal(c.MemoryArchive)

	query := `
		INSERT INTO characters (
			id, name, scenario_title, cover_image, avatar, description, personality, scenario, first_mes, mes_example,
			system_prompt, post_history_instructions, creator_notes, tags_json,
			alternate_greetings_json, emotion_map_json, world_id, location, created_at, metrics_json, memory_notes_json, memory_summary, memory_archive_json,
			current_look, following_player
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name=excluded.name,
			scenario_title=excluded.scenario_title,
			cover_image=excluded.cover_image,
			avatar=excluded.avatar,
			description=excluded.description,
			personality=excluded.personality,
			scenario=excluded.scenario,
			first_mes=excluded.first_mes,
			mes_example=excluded.mes_example,
			system_prompt=excluded.system_prompt,
			post_history_instructions=excluded.post_history_instructions,
			creator_notes=excluded.creator_notes,
			tags_json=excluded.tags_json,
			alternate_greetings_json=excluded.alternate_greetings_json,
			emotion_map_json=excluded.emotion_map_json,
			world_id=excluded.world_id,
			location=excluded.location,
			metrics_json=excluded.metrics_json,
			memory_notes_json=excluded.memory_notes_json,
			memory_summary=excluded.memory_summary,
			memory_archive_json=excluded.memory_archive_json,
			current_look=excluded.current_look,
			following_player=excluded.following_player
	`
	_, err := s.db.Exec(query,
		c.ID, c.Name, c.ScenarioTitle, c.CoverImage, c.Avatar, c.Description, c.Personality, c.Scenario, c.FirstMes, c.MesExample,
		c.SystemPrompt, c.PostHistoryInstruction, c.CreatorNotes, string(tagsJSON),
		string(greetingsJSON), string(emotionJSON), c.WorldID, c.Location, c.CreatedAt, string(metricsJSON), string(memoryNotesJSON), c.MemorySummary, string(memoryArchiveJSON),
		c.CurrentLook, boolToInt(c.FollowingPlayer),
	)
	return err
}

func (s *Storage) DeleteCharacter(id string) error {
	_, err := s.db.Exec("DELETE FROM characters WHERE id = ?", id)
	return err
}

func (s *Storage) GetOrCreateChat(characterID string) (*model.Chat, error) {
	row := s.db.QueryRow("SELECT id, character_id, title, created_at, updated_at FROM chats WHERE character_id = ? ORDER BY updated_at DESC LIMIT 1", characterID)
	var chat model.Chat
	err := row.Scan(&chat.ID, &chat.CharacterID, &chat.Title, &chat.CreatedAt, &chat.UpdatedAt)
	if err == nil {
		return &chat, nil
	}

	char, err := s.GetCharacter(characterID)
	if err != nil {
		return nil, fmt.Errorf("character not found: %w", err)
	}

	newChat := &model.Chat{
		ID:          uuid.New().String(),
		CharacterID: characterID,
		Title:       char.ScenarioTitle,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	_, err = s.db.Exec("INSERT INTO chats (id, character_id, title, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		newChat.ID, newChat.CharacterID, newChat.Title, newChat.CreatedAt, newChat.UpdatedAt)
	if err != nil {
		return nil, err
	}

	if char.FirstMes != "" {
		firstMsg := &model.Message{
			ID:                uuid.New().String(),
			ChatID:            newChat.ID,
			Role:              "assistant",
			Content:           char.FirstMes,
			Swipes:            []string{char.FirstMes},
			CurrentSwipeIndex: 0,
			CreatedAt:         time.Now(),
		}
		_ = s.SaveMessage(firstMsg)
	}

	return newChat, nil
}

func (s *Storage) ListMessages(chatID string) ([]*model.Message, error) {
	rows, err := s.db.Query("SELECT id, chat_id, role, content, swipes_json, current_swipe_index, emotion, created_at FROM messages WHERE chat_id = ? ORDER BY created_at ASC, id ASC", chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanMessages(rows)
}

func (s *Storage) ListMessagePage(chatID string, pageSize int, beforeID string) ([]*model.Message, bool, error) {
	if pageSize < 1 {
		pageSize = 50
	}
	if pageSize > 100 {
		pageSize = 100
	}

	query := "SELECT id, chat_id, role, content, swipes_json, current_swipe_index, emotion, created_at FROM messages WHERE chat_id = ?"
	args := []interface{}{chatID}
	if beforeID != "" {
		var cursorTime time.Time
		var cursorID string
		if err := s.db.QueryRow("SELECT created_at, id FROM messages WHERE chat_id = ? AND id = ?", chatID, beforeID).Scan(&cursorTime, &cursorID); err != nil {
			if err == sql.ErrNoRows {
				return []*model.Message{}, false, nil
			}
			return nil, false, err
		}
		query += " AND (created_at < ? OR (created_at = ? AND id < ?))"
		args = append(args, cursorTime, cursorTime, cursorID)
	}
	query += " ORDER BY created_at DESC, id DESC LIMIT ?"
	args = append(args, pageSize+1)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	messages, err := scanMessages(rows)
	if err != nil {
		return nil, false, err
	}

	hasMore := len(messages) > pageSize
	if hasMore {
		messages = messages[:pageSize]
	}
	for left, right := 0, len(messages)-1; left < right; left, right = left+1, right-1 {
		messages[left], messages[right] = messages[right], messages[left]
	}
	return messages, hasMore, nil
}

func (s *Storage) GetMessage(chatID, messageID string) (*model.Message, error) {
	rows, err := s.db.Query("SELECT id, chat_id, role, content, swipes_json, current_swipe_index, emotion, created_at FROM messages WHERE chat_id = ? AND id = ?", chatID, messageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	messages, err := scanMessages(rows)
	if err != nil {
		return nil, err
	}
	if len(messages) == 0 {
		return nil, sql.ErrNoRows
	}
	return messages[0], nil
}

func scanMessages(rows *sql.Rows) ([]*model.Message, error) {
	var list []*model.Message
	for rows.Next() {
		var m model.Message
		var swipesJSON sql.NullString
		var emotion sql.NullString
		if err := rows.Scan(&m.ID, &m.ChatID, &m.Role, &m.Content, &swipesJSON, &m.CurrentSwipeIndex, &emotion, &m.CreatedAt); err != nil {
			return nil, err
		}
		if swipesJSON.Valid && swipesJSON.String != "" {
			_ = json.Unmarshal([]byte(swipesJSON.String), &m.Swipes)
		}
		if len(m.Swipes) == 0 && m.Content != "" {
			m.Swipes = []string{m.Content}
		}
		if emotion.Valid {
			m.Emotion = emotion.String
		}
		list = append(list, &m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

func (s *Storage) SaveMessage(m *model.Message) error {
	if m.ID == "" {
		m.ID = uuid.New().String()
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now()
	}
	if len(m.Swipes) == 0 && m.Content != "" {
		m.Swipes = []string{m.Content}
	}

	swipesJSON, _ := json.Marshal(m.Swipes)
	query := `
		INSERT INTO messages (id, chat_id, role, content, swipes_json, current_swipe_index, emotion, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			content=excluded.content,
			swipes_json=excluded.swipes_json,
			current_swipe_index=excluded.current_swipe_index,
			emotion=excluded.emotion
	`
	_, err := s.db.Exec(query, m.ID, m.ChatID, m.Role, m.Content, string(swipesJSON), m.CurrentSwipeIndex, m.Emotion, m.CreatedAt)
	if err == nil {
		_, _ = s.db.Exec("UPDATE chats SET updated_at = ? WHERE id = ?", time.Now(), m.ChatID)
	}
	return err
}

func (s *Storage) DeleteMessage(id string) error {
	_, err := s.db.Exec("DELETE FROM messages WHERE id = ?", id)
	return err
}

func (s *Storage) ClearChatMessages(chatID string) error {
	_, err := s.db.Exec("DELETE FROM messages WHERE chat_id = ?", chatID)
	return err
}

// ================= Open Worlds Operations =================

func (s *Storage) ListWorlds() ([]*model.World, error) {
	query := `
		SELECT w.id, w.title, w.cover_image, w.description, w.worldview, w.tags_json,
		       w.current_location, w.locations_json, w.npcs_json, w.player_json,
		       COALESCE(w.character_ids_json, '[]'), COALESCE(w.model, ''),
		       w.created_at, w.updated_at,
		       (SELECT COUNT(*) FROM world_messages wm WHERE wm.world_id = w.id) as msg_count
		FROM worlds w ORDER BY w.updated_at DESC
	`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*model.World
	for rows.Next() {
		var w model.World
		var tagsJSON, locsJSON, npcsJSON, playerJSON, charIDsJSON sql.NullString
		if err := rows.Scan(
			&w.ID, &w.Title, &w.CoverImage, &w.Description, &w.Worldview, &tagsJSON,
			&w.CurrentLocation, &locsJSON, &npcsJSON, &playerJSON, &charIDsJSON, &w.Model,
			&w.CreatedAt, &w.UpdatedAt, &w.MessageCount,
		); err != nil {
			return nil, err
		}

		if tagsJSON.Valid {
			_ = json.Unmarshal([]byte(tagsJSON.String), &w.Tags)
		}
		if locsJSON.Valid {
			_ = json.Unmarshal([]byte(locsJSON.String), &w.Locations)
		}
		if npcsJSON.Valid {
			_ = json.Unmarshal([]byte(npcsJSON.String), &w.NPCs)
		}
		if playerJSON.Valid {
			_ = json.Unmarshal([]byte(playerJSON.String), &w.Player)
		}
		if charIDsJSON.Valid && charIDsJSON.String != "" {
			_ = json.Unmarshal([]byte(charIDsJSON.String), &w.CharacterIDs)
		}
		list = append(list, &w)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.hydrateWorldCharactersBatch(list); err != nil {
		return nil, err
	}
	return list, nil
}

func (s *Storage) GetWorld(id string) (*model.World, error) {
	query := `
		SELECT w.id, w.title, w.cover_image, w.description, w.worldview, w.tags_json,
		       w.current_location, w.locations_json, w.npcs_json, w.player_json,
		       COALESCE(w.character_ids_json, '[]'), COALESCE(w.model, ''), COALESCE(w.history_digest, ''),
		       w.created_at, w.updated_at,
		       (SELECT COUNT(*) FROM world_messages wm WHERE wm.world_id = w.id) as msg_count
		FROM worlds w WHERE w.id = ?
	`
	row := s.db.QueryRow(query, id)

	var w model.World
	var tagsJSON, locsJSON, npcsJSON, playerJSON, charIDsJSON sql.NullString
	if err := row.Scan(
		&w.ID, &w.Title, &w.CoverImage, &w.Description, &w.Worldview, &tagsJSON,
		&w.CurrentLocation, &locsJSON, &npcsJSON, &playerJSON, &charIDsJSON, &w.Model, &w.HistoryDigest,
		&w.CreatedAt, &w.UpdatedAt, &w.MessageCount,
	); err != nil {
		return nil, err
	}

	if tagsJSON.Valid {
		_ = json.Unmarshal([]byte(tagsJSON.String), &w.Tags)
	}
	if locsJSON.Valid {
		_ = json.Unmarshal([]byte(locsJSON.String), &w.Locations)
	}
	if npcsJSON.Valid {
		_ = json.Unmarshal([]byte(npcsJSON.String), &w.NPCs)
	}
	for i := range w.NPCs {
		if w.NPCs[i].Metrics == nil {
			def := model.DefaultCharacterMetrics()
			w.NPCs[i].Metrics = &def
		}
	}
	if playerJSON.Valid {
		_ = json.Unmarshal([]byte(playerJSON.String), &w.Player)
	}
	if charIDsJSON.Valid && charIDsJSON.String != "" {
		_ = json.Unmarshal([]byte(charIDsJSON.String), &w.CharacterIDs)
	}
	if err := s.hydrateWorldCharactersBatch([]*model.World{&w}); err != nil {
		return nil, err
	}
	for _, c := range w.Characters {
		if c.Metrics == nil {
			for _, npc := range w.NPCs {
				if (npc.Name == c.Name || strings.Contains(c.Name, npc.Name)) && npc.Metrics != nil {
					cp := *npc.Metrics
					c.Metrics = &cp
					break
				}
			}
			if c.Metrics == nil {
				def := model.DefaultCharacterMetrics()
				c.Metrics = &def
			}
		}
	}
	return &w, nil
}

func (s *Storage) hydrateWorldCharactersBatch(worlds []*model.World) error {
	if len(worlds) == 0 {
		return nil
	}

	characterIDs := make([]string, 0)
	worldIDs := make([]string, 0, len(worlds))
	seenIDs := make(map[string]bool)
	for _, world := range worlds {
		if world == nil {
			continue
		}
		world.Characters = make([]*model.Character, 0)
		worldIDs = append(worldIDs, world.ID)
		for _, id := range world.CharacterIDs {
			if id != "" && !seenIDs[id] {
				seenIDs[id] = true
				characterIDs = append(characterIDs, id)
			}
		}
	}

	conditions := make([]string, 0, 2)
	args := make([]interface{}, 0, len(characterIDs)+len(worldIDs))
	if len(characterIDs) > 0 {
		conditions = append(conditions, "c.id IN ("+placeholders(len(characterIDs))+")")
		for _, id := range characterIDs {
			args = append(args, id)
		}
	}
	if len(worldIDs) > 0 {
		conditions = append(conditions, "c.world_id IN ("+placeholders(len(worldIDs))+")")
		for _, id := range worldIDs {
			args = append(args, id)
		}
	}

	var characters []*model.Character
	if len(conditions) > 0 {
		var err error
		characters, err = s.listCharactersFiltered(conditions, args)
		if err != nil {
			return err
		}
	}
	charactersByID := make(map[string]*model.Character, len(characters))
	charactersByWorldID := make(map[string][]*model.Character)
	for _, character := range characters {
		charactersByID[character.ID] = character
		if character.WorldID != "" {
			charactersByWorldID[character.WorldID] = append(charactersByWorldID[character.WorldID], character)
		}
	}

	fallbackWorlds := make([]*model.World, 0)
	for _, world := range worlds {
		if world == nil {
			continue
		}
		seen := make(map[string]bool)
		for _, id := range world.CharacterIDs {
			if character := charactersByID[id]; character != nil && !seen[id] {
				seen[id] = true
				world.Characters = append(world.Characters, character)
			}
		}
		for _, character := range charactersByWorldID[world.ID] {
			if !seen[character.ID] {
				seen[character.ID] = true
				world.Characters = append(world.Characters, character)
				world.CharacterIDs = append(world.CharacterIDs, character.ID)
			}
		}
		if len(world.Characters) == 0 && len(world.NPCs) > 0 {
			fallbackWorlds = append(fallbackWorlds, world)
		}
	}

	if len(fallbackWorlds) == 0 {
		return nil
	}
	allCharacters, err := s.ListCharacters()
	if err != nil {
		return err
	}
	for _, world := range fallbackWorlds {
		seen := make(map[string]bool)
		for _, npc := range world.NPCs {
			for _, character := range allCharacters {
				if !seen[character.ID] && (character.Name == npc.Name || strings.Contains(character.Name, npc.Name) || strings.Contains(npc.Name, character.Name)) {
					seen[character.ID] = true
					if character.Location == "" {
						character.Location = npc.Location
					}
					world.Characters = append(world.Characters, character)
					world.CharacterIDs = append(world.CharacterIDs, character.ID)
					break
				}
			}
		}
	}
	return nil
}

func placeholders(count int) string {
	return strings.TrimRight(strings.Repeat("?,", count), ",")
}

func (s *Storage) SaveWorld(w *model.World) error {
	s.worldWrite.Lock()
	defer s.worldWrite.Unlock()
	return s.saveWorld(w)
}

// UpdateWorld applies a short read-modify-write operation to the latest persisted world.
// The callback must not perform network I/O while the storage write lock is held.
func (s *Storage) UpdateWorld(id string, update func(*model.World) (bool, error)) (*model.World, error) {
	s.worldWrite.Lock()
	defer s.worldWrite.Unlock()

	world, err := s.GetWorld(id)
	if err != nil {
		return nil, err
	}
	changed, err := update(world)
	if err != nil {
		return nil, err
	}
	if changed {
		if err := s.saveWorld(world); err != nil {
			return nil, err
		}
	}
	return world, nil
}

func (s *Storage) saveWorld(w *model.World) error {
	if w.ID == "" {
		w.ID = uuid.New().String()
	}
	if w.CreatedAt.IsZero() {
		w.CreatedAt = time.Now()
	}
	w.UpdatedAt = time.Now()

	tagsJSON, _ := json.Marshal(w.Tags)
	locsJSON, _ := json.Marshal(w.Locations)
	npcsJSON, _ := json.Marshal(w.NPCs)
	playerJSON, _ := json.Marshal(w.Player)
	charIDsJSON, _ := json.Marshal(w.CharacterIDs)

	query := `
		INSERT INTO worlds (
			id, title, cover_image, description, worldview, tags_json,
			current_location, locations_json, npcs_json, player_json, character_ids_json, model, history_digest, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title=excluded.title,
			cover_image=excluded.cover_image,
			description=excluded.description,
			worldview=excluded.worldview,
			tags_json=excluded.tags_json,
			current_location=excluded.current_location,
			locations_json=excluded.locations_json,
			npcs_json=excluded.npcs_json,
			player_json=excluded.player_json,
			character_ids_json=excluded.character_ids_json,
			model=excluded.model,
			history_digest=excluded.history_digest,
			updated_at=excluded.updated_at
	`
	_, err := s.db.Exec(query,
		w.ID, w.Title, w.CoverImage, w.Description, w.Worldview, string(tagsJSON),
		w.CurrentLocation, string(locsJSON), string(npcsJSON), string(playerJSON), string(charIDsJSON),
		w.Model, w.HistoryDigest, w.CreatedAt, w.UpdatedAt,
	)
	return err
}

func (s *Storage) BindCharacterToWorld(worldID string, characterID string, location string) error {
	_, err := s.UpdateWorld(worldID, func(w *model.World) (bool, error) {
		exists := false
		for _, id := range w.CharacterIDs {
			if id == characterID {
				exists = true
				break
			}
		}
		if !exists {
			w.CharacterIDs = append(w.CharacterIDs, characterID)
		}

		char, err := s.GetCharacter(characterID)
		if err == nil && char != nil {
			char.WorldID = worldID
			if location != "" {
				char.Location = location
			} else if char.Location == "" {
				char.Location = w.CurrentLocation
			}
			_ = s.SaveCharacter(char)

			npcIdx := -1
			for i, n := range w.NPCs {
				if n.Name == char.Name || n.ID == "npc_"+char.ID {
					npcIdx = i
					break
				}
			}
			npcObj := model.WorldNPC{ID: "npc_" + char.ID, Name: char.Name, Avatar: char.Avatar, Title: char.ScenarioTitle, Personality: char.Personality, Location: char.Location, Description: char.Description}
			if npcIdx >= 0 {
				w.NPCs[npcIdx] = npcObj
			} else {
				w.NPCs = append(w.NPCs, npcObj)
			}
		}
		return true, nil
	})
	return err
}

func (s *Storage) UnbindCharacterFromWorld(worldID string, characterID string) error {
	_, err := s.UpdateWorld(worldID, func(w *model.World) (bool, error) {
		newIDs := make([]string, 0, len(w.CharacterIDs))
		for _, id := range w.CharacterIDs {
			if id != characterID {
				newIDs = append(newIDs, id)
			}
		}
		w.CharacterIDs = newIDs

		char, err := s.GetCharacter(characterID)
		if err == nil && char != nil {
			if char.WorldID == worldID {
				char.WorldID = ""
				_ = s.SaveCharacter(char)
			}
			newNPCs := make([]model.WorldNPC, 0, len(w.NPCs))
			for _, n := range w.NPCs {
				if n.Name != char.Name && n.ID != "npc_"+char.ID {
					newNPCs = append(newNPCs, n)
				}
			}
			w.NPCs = newNPCs
		}
		return true, nil
	})
	return err
}

func (s *Storage) DeleteWorld(id string) error {
	_, err := s.db.Exec("DELETE FROM worlds WHERE id = ?", id)
	return err
}

func (s *Storage) ListWorldMessages(worldID string) ([]*model.WorldMessage, error) {
	rows, err := s.db.Query(`
		SELECT id, world_id, role, speaker_name, speaker_avatar, content, location, choices_json, created_at
		FROM world_messages WHERE world_id = ? ORDER BY created_at ASC, id ASC
	`, worldID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanWorldMessages(rows)
}

func (s *Storage) ListRecentWorldMessages(worldID string, limit int) ([]*model.WorldMessage, error) {
	if limit < 1 {
		limit = 16
	}
	rows, err := s.db.Query(`
		SELECT id, world_id, role, speaker_name, speaker_avatar, content, location, choices_json, created_at
		FROM world_messages WHERE world_id = ? ORDER BY created_at DESC, id DESC LIMIT ?
	`, worldID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	messages, err := scanWorldMessages(rows)
	if err != nil {
		return nil, err
	}
	for left, right := 0, len(messages)-1; left < right; left, right = left+1, right-1 {
		messages[left], messages[right] = messages[right], messages[left]
	}
	return messages, nil
}

func (s *Storage) GetLatestWorldMessage(worldID, role string) (*model.WorldMessage, error) {
	query := `SELECT id, world_id, role, speaker_name, speaker_avatar, content, location, choices_json, created_at FROM world_messages WHERE world_id = ?`
	args := []interface{}{worldID}
	if role != "" {
		query += " AND role = ?"
		args = append(args, role)
	}
	query += " ORDER BY created_at DESC, id DESC LIMIT 1"
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	messages, err := scanWorldMessages(rows)
	if err != nil {
		return nil, err
	}
	if len(messages) == 0 {
		return nil, sql.ErrNoRows
	}
	return messages[0], nil
}

func scanWorldMessages(rows *sql.Rows) ([]*model.WorldMessage, error) {
	var list []*model.WorldMessage
	for rows.Next() {
		var message model.WorldMessage
		var choicesJSON sql.NullString
		if err := rows.Scan(
			&message.ID, &message.WorldID, &message.Role, &message.SpeakerName, &message.SpeakerAvatar,
			&message.Content, &message.Location, &choicesJSON, &message.CreatedAt,
		); err != nil {
			return nil, err
		}
		if choicesJSON.Valid && choicesJSON.String != "" {
			_ = json.Unmarshal([]byte(choicesJSON.String), &message.Choices)
		}
		list = append(list, &message)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

func (s *Storage) SaveWorldMessage(m *model.WorldMessage) error {
	if m.ID == "" {
		m.ID = uuid.New().String()
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now()
	}

	choicesJSON, _ := json.Marshal(m.Choices)
	query := `
		INSERT INTO world_messages (id, world_id, role, speaker_name, speaker_avatar, content, location, choices_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			content=excluded.content,
			choices_json=excluded.choices_json
	`
	_, err := s.db.Exec(query,
		m.ID, m.WorldID, m.Role, m.SpeakerName, m.SpeakerAvatar,
		m.Content, m.Location, string(choicesJSON), m.CreatedAt,
	)
	if err == nil {
		_, _ = s.db.Exec("UPDATE worlds SET updated_at = ? WHERE id = ?", time.Now(), m.WorldID)
	}
	return err
}

func (s *Storage) DeleteWorldMessage(msgID string) error {
	_, err := s.db.Exec("DELETE FROM world_messages WHERE id = ?", msgID)
	return err
}

func (s *Storage) ClearWorldMessages(worldID string) error {
	_, err := s.db.Exec("DELETE FROM world_messages WHERE world_id = ?", worldID)
	return err
}

// ================= Settings Operations =================

func (s *Storage) GetSettings() (*model.Settings, error) {
	row := s.db.QueryRow("SELECT data_json FROM settings WHERE id = 1")
	var dataJSON string
	err := row.Scan(&dataJSON)
	if err != nil {
		defaultSettings := &model.Settings{
			Provider:     "openai",
			BaseURL:      "https://api.openai.com/v1",
			APIKey:       "",
			Model:        "deepseek-chat",
			UserPersona:  "旅行者",
			UserDesc:     "一位身手矫健、见多识广的冒险者。",
			Temperature:  0.85,
			TopP:         0.95,
			MaxTokens:    1200,
			ContextLimit: 4096,
			MockMode:     true,
		}
		_ = s.SaveSettings(defaultSettings)
		return defaultSettings, nil
	}

	var st model.Settings
	if err := json.Unmarshal([]byte(dataJSON), &st); err != nil {
		return nil, err
	}
	return &st, nil
}

func (s *Storage) SaveSettings(st *model.Settings) error {
	dataJSON, err := json.Marshal(st)
	if err != nil {
		return err
	}
	query := `
		INSERT INTO settings (id, data_json) VALUES (1, ?)
		ON CONFLICT(id) DO UPDATE SET data_json=excluded.data_json
	`
	_, err = s.db.Exec(query, string(dataJSON))
	return err
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
