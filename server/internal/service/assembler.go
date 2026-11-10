package service

import (
	"encoding/json"
	"fmt"
	"qingzhou/server/internal/model"
	"regexp"
	"strings"
	"time"
)

type LLMMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ================= Single Character Context Assembler =================

type ContextAssembler struct{}

func NewContextAssembler() *ContextAssembler {
	return &ContextAssembler{}
}

func (ca *ContextAssembler) AssemblePrompt(
	char *model.Character,
	userPersona string,
	userDesc string,
	history []*model.Message,
	newMsg string,
) []LLMMessage {
	if userPersona == "" {
		userPersona = "旅行者"
	}

	replaceMacros := func(text string) string {
		t := strings.ReplaceAll(text, "{{char}}", char.Name)
		t = strings.ReplaceAll(t, "{{user}}", userPersona)
		t = strings.ReplaceAll(t, "{{time}}", time.Now().Format("15:04"))
		t = strings.ReplaceAll(t, "{{date}}", time.Now().Format("2006-01-02"))
		return t
	}

	var messages []LLMMessage

	var sysBuilder strings.Builder
	if char.SystemPrompt != "" {
		sysBuilder.WriteString(replaceMacros(char.SystemPrompt))
		sysBuilder.WriteString("\n\n")
	} else {
		sysBuilder.WriteString(fmt.Sprintf("你正在与用户进行高质量的角色扮演。你的角色名是【%s】。请完全沉浸于该角色的人设中，语言、心理活动、神态动作务必符合设定。动作描写使用星号包裹（如 *轻笑一声*）。\n\n", char.Name))
	}

	if char.Description != "" {
		sysBuilder.WriteString("【角色外貌与背景】:\n" + replaceMacros(char.Description) + "\n\n")
	}
	if char.Personality != "" {
		sysBuilder.WriteString("【角色性格特征】:\n" + replaceMacros(char.Personality) + "\n\n")
	}
	if char.Scenario != "" {
		sysBuilder.WriteString("【当前场景设定】:\n" + replaceMacros(char.Scenario) + "\n\n")
	}
	if userDesc != "" {
		sysBuilder.WriteString(fmt.Sprintf("【玩家（%s）的设定】:\n%s\n\n", userPersona, replaceMacros(userDesc)))
	}

	messages = append(messages, LLMMessage{
		Role:    "system",
		Content: strings.TrimSpace(sysBuilder.String()),
	})

	if char.MesExample != "" {
		cleanedExample := replaceMacros(char.MesExample)
		messages = append(messages, LLMMessage{
			Role:    "system",
			Content: "【对话风格范例】:\n" + cleanedExample,
		})
	}

	limit := 30
	startIdx := 0
	if len(history) > limit {
		startIdx = len(history) - limit
	}

	for i := startIdx; i < len(history); i++ {
		m := history[i]
		content := m.Content
		if m.Role == "assistant" && len(m.Swipes) > 0 {
			idx := m.CurrentSwipeIndex
			if idx >= 0 && idx < len(m.Swipes) {
				content = m.Swipes[idx]
			}
		}

		messages = append(messages, LLMMessage{
			Role:    m.Role,
			Content: content,
		})
	}

	if newMsg != "" {
		messages = append(messages, LLMMessage{
			Role:    "user",
			Content: newMsg,
		})
	}

	postInstruction := char.PostHistoryInstruction
	if postInstruction == "" {
		postInstruction = fmt.Sprintf("[扮演提示: 保持%s的人设与语气，自然地推进剧情。在回复末尾可选附带情绪标签如 [EMOTION: happy/angry/blush/thoughtful/smug/sad/shocked/neutral]]", char.Name)
	} else {
		postInstruction = replaceMacros(postInstruction)
	}

	messages = append(messages, LLMMessage{
		Role:    "system",
		Content: postInstruction,
	})

	return messages
}

// ================= Open World DM Context Assembler =================

type WorldContextAssembler struct{}

func NewWorldContextAssembler() *WorldContextAssembler {
	return &WorldContextAssembler{}
}

func formatCharacterMetrics(m *model.CharacterMetrics) string {
	if m == nil {
		def := model.DefaultCharacterMetrics()
		m = &def
	}
	affecTitle := "初识陌生"
	if m.Affection >= 85 {
		affecTitle = "倾心誓约/深情极度依恋"
	} else if m.Affection >= 65 {
		affecTitle = "信赖亲密/情深意重"
	} else if m.Affection >= 40 {
		affecTitle = "心生好感/温和友善"
	} else if m.Affection >= 20 {
		affecTitle = "客套生疏/略显生分"
	} else {
		affecTitle = "冷淡厌恶/心生排斥"
	}

	fearTitle := "从容无畏"
	if m.Fear >= 80 {
		fearTitle = "惊恐万状/战战兢兢"
	} else if m.Fear >= 60 {
		fearTitle = "畏惧忌惮/极度敬畏"
	} else if m.Fear >= 35 {
		fearTitle = "心怀提防/暗自警惕"
	}

	obedTitle := "自主独立"
	if m.Obedience >= 80 {
		obedTitle = "百依百顺/绝对服从"
	} else if m.Obedience >= 60 {
		obedTitle = "恭顺遵从/积极配合"
	} else if m.Obedience >= 35 {
		obedTitle = "礼貌客气/偶有主见"
	} else if m.Obedience < 20 {
		obedTitle = "桀骜反抗/心存抵触"
	}

	trustTitle := "保持距离"
	if m.Trust >= 80 {
		trustTitle = "推心置腹/至信不疑"
	} else if m.Trust >= 60 {
		trustTitle = "深受信赖/倾心相商"
	} else if m.Trust >= 35 {
		trustTitle = "基本认可/略有防备"
	} else if m.Trust < 20 {
		trustTitle = "戒备猜忌/互不信任"
	}

	mood := m.Mood
	if mood == "" {
		mood = "平静"
	}

	// Generate explicit, unignorable behavioral directive based on the actual metrics
	var directives []string
	if m.Obedience >= 70 && m.Fear >= 70 {
		directives = append(directives, "【行为状态：彻底慑服】角色已被完全震慑臣服！身心微颤、战战兢兢，对玩家【绝对惟命是从】。严禁傲慢推诿、严禁故意推脱拒绝、严禁冷嘲热讽！必须有问必答、温驯顺从！")
	} else {
		if m.Obedience >= 70 {
			directives = append(directives, "【服从准则：百依百顺】服从度极高，必须言听计从、顺从照办，严禁借故推托或无理抗拒！")
		} else if m.Obedience >= 50 {
			directives = append(directives, "【服从准则：恭敬配合】态度端正，积极配合玩家要求，绝不故意刁难。")
		}

		if m.Fear >= 70 {
			directives = append(directives, "【恐惧准则：极度畏惧】对玩家充满敬畏忌惮，绝不敢有半分轻慢抗拒，言辞极度小心翼翼！")
		}
	}

	if m.Trust >= 75 {
		directives = append(directives, "【信任准则：推心置腹】视玩家为至高知己与唯一依靠，毫无戒心防备，倾心坦白，绝无虚伪闪烁或推诿之词！")
	} else if m.Trust < 20 {
		directives = append(directives, "【信任准则：暗中戒备】心存防范，不愿轻易交付真心或深层秘密。")
	}

	if m.Affection >= 75 {
		directives = append(directives, "【情感准则：深情依恋】对玩家满怀深情体贴，言语神色尽显眷恋与柔情。")
	}

	directiveText := strings.Join(directives, "；")
	if directiveText == "" {
		directiveText = "遵从角色性格与当前心境常态演进。"
	}

	return fmt.Sprintf("生命[%d/%d] | 好感:%d/100(%s) | 恐惧:%d/100(%s) | 服从:%d/100(%s) | 信任:%d/100(%s) | 心境:[%s]\n    ⚡ 角色当前言行绝对支配法则: %s",
		m.HP, m.MaxHP, m.Affection, affecTitle, m.Fear, fearTitle, m.Obedience, obedTitle, m.Trust, trustTitle, mood, directiveText)
}

func (ca *WorldContextAssembler) AssembleWorldPrompt(
	world *model.World,
	history []*model.WorldMessage,
	newAction string,
	targetNPC string,
	moveTo string,
	mode string,
) []LLMMessage {
	var messages []LLMMessage

	var curLoc model.WorldLocation
	for _, l := range world.Locations {
		if l.Name == world.CurrentLocation {
			curLoc = l
			break
		}
	}
	if curLoc.Name == "" && len(world.Locations) > 0 {
		curLoc = world.Locations[0]
	}

	var presentNPCs []model.WorldNPC
	for _, npc := range world.NPCs {
		if npc.Location == curLoc.Name {
			presentNPCs = append(presentNPCs, npc)
		}
	}

	var presentChars []*model.Character
	for _, c := range world.Characters {
		if c.Location == curLoc.Name || (c.Location == "" && len(presentChars) == 0) {
			presentChars = append(presentChars, c)
		}
	}
	if targetNPC != "" {
		targetAlreadyPresent := false
		for _, c := range presentChars {
			if c.Name == targetNPC || strings.Contains(c.Name, targetNPC) || strings.Contains(targetNPC, c.Name) {
				targetAlreadyPresent = true
				break
			}
		}
		if !targetAlreadyPresent {
			for _, c := range world.Characters {
				if c.Name == targetNPC || strings.Contains(c.Name, targetNPC) || strings.Contains(targetNPC, c.Name) {
					presentChars = append(presentChars, c)
					break
				}
			}
		}
	}

	var sys strings.Builder
	sys.WriteString("【你现在的核心身份：开放世界 TRPG 地下城主 (Game Master / DM)】\n")
	sys.WriteString(fmt.Sprintf("你正在主持一场高沉浸感的大世界角色扮演冒险。当前开放世界：《%s》。\n\n", world.Title))

	sys.WriteString("【大世界背景与规则设定】:\n")
	sys.WriteString(world.Worldview + "\n\n")

	if moveTo != "" {
		sys.WriteString(fmt.Sprintf("【重要场景转场事件】: 玩家已动身前往并正式抵达【%s】！\n", curLoc.Name))
		sys.WriteString(fmt.Sprintf("请务必在叙述中生动描写玩家移步抵达【%s】的过程、新地点的环境陈设与初见氛围，并让该地点在场的重要角色与人物自然出场互动！\n\n", curLoc.Name))
	}

	sys.WriteString("【当前场景环境】:\n")
	sys.WriteString(fmt.Sprintf("当前所处地点: 【%s】\n", curLoc.Name))
	sys.WriteString(fmt.Sprintf("场景环境描写: %s\n", curLoc.Description))
	if len(curLoc.Connected) > 0 {
		sys.WriteString(fmt.Sprintf("可连通移动的区域: %s\n", strings.Join(curLoc.Connected, "、")))
	}
	sys.WriteString("\n")

	if len(curLoc.MemoryNotes) > 0 {
		sys.WriteString("【当前场景历史沉淀与往事痕迹 (空间专属长期记忆，重返依然有效)】:\n")
		for _, note := range curLoc.MemoryNotes {
			sys.WriteString(fmt.Sprintf("- %s\n", note))
		}
		sys.WriteString("\n")
	}

	sys.WriteString("【当前在大世界中在场的绑定角色与重要人物】:\n")
	hasCharactersOrNPCs := false
	if len(presentChars) > 0 {
		hasCharactersOrNPCs = true
		for _, c := range presentChars {
			sys.WriteString(fmt.Sprintf("- **%s** (%s):\n  - 性格人设: %s\n  - 外貌身世: %s\n  - 量化心理状态: %s\n", c.Name, c.ScenarioTitle, c.Personality, c.Description, formatCharacterMetrics(c.Metrics)))
			if c.SystemPrompt != "" {
				sys.WriteString(fmt.Sprintf("  - 人设提示词: %s\n", c.SystemPrompt))
			}
		}
	}
	for _, npc := range presentNPCs {
		// Avoid duplicate if already covered by presentChars
		alreadyAdded := false
		for _, c := range presentChars {
			if c.Name == npc.Name {
				alreadyAdded = true
				break
			}
		}
		if !alreadyAdded {
			hasCharactersOrNPCs = true
			sys.WriteString(fmt.Sprintf("- **%s** (%s): 性格[%s]，外貌与特征[%s]\n  - 量化心理状态: %s\n", npc.Name, npc.Title, npc.Personality, npc.Description, formatCharacterMetrics(npc.Metrics)))
		}
	}
	if !hasCharactersOrNPCs {
		sys.WriteString("当前区域暂无特殊命名的重要角色，只有周围普通的路人或环境生物。\n")
	}
	sys.WriteString("\n")

	sys.WriteString("【玩家当前角色状态 (Player State - 底层系统真实数据，绝对不可口胡违背)】:\n")
	sys.WriteString(fmt.Sprintf("称谓: %s (%s)\n", world.Player.Name, world.Player.Title))
	sys.WriteString(fmt.Sprintf("生命值 (HP): %d/%d | 随身现金: %d G | 钱庄储蓄: %d G | 状态: %s\n", world.Player.HP, world.Player.MaxHP, world.Player.Gold, world.Player.BankGold, world.Player.Status))
	if len(world.Player.InventoryItems) > 0 {
		var invStrs []string
		for _, item := range world.Player.InventoryItems {
			invStrs = append(invStrs, fmt.Sprintf("【%s】x%d (%s)", item.Name, item.Count, item.Description))
		}
		sys.WriteString(fmt.Sprintf("行囊背包物品: %s\n", strings.Join(invStrs, "、")))
	} else if len(world.Player.Inventory) > 0 {
		sys.WriteString(fmt.Sprintf("行囊背包物品: %s\n", strings.Join(world.Player.Inventory, ", ")))
	} else {
		sys.WriteString("行囊背包物品: 当前空空如也\n")
	}

	if curLoc.HasBank {
		sys.WriteString("区域金融设施: 本区域设有【钱庄/银行通汇点】，支持存取随身金币。\n")
	}
	if len(curLoc.ShopItems) > 0 {
		sys.WriteString("当前区域在售商品货架 (严格按明码实价交易，金币不足无法购买):\n")
		for _, item := range curLoc.ShopItems {
			sys.WriteString(fmt.Sprintf("- 【%s】 定价: %d G | 商人/货架: %s | 简介: %s\n", item.Name, item.Price, item.Merchant, item.Description))
		}
	}
	if len(world.Player.Quests) > 0 {
		sys.WriteString(fmt.Sprintf("当前任务与线索: %s\n", strings.Join(world.Player.Quests, " | ")))
	}
	sys.WriteString("\n")

	sys.WriteString(`【世界意志 (DM / Game Master) 核心执裁与叙事准则】:
你扮演的是本开放大世界的【世界意志 (DM / Game Master)】，你是执掌大千世界运转与全知全景叙事的主持人，绝非单个 NPC 自身！
你的最高使命：打造如同殿堂级跑团与沉浸式互动小说的顶级体验。

1. 深度融合玩家言行（至关重要，解决交互生硬的黄金法则）：
   - 玩家输入的往往是概括性的行动意向或言论（如“委婉暗示她命数多舛，愿助她逆转天机”或“向黛玉请安并递上一方手帕”）。
   - ⚠️ 绝对严禁一上来就跳过玩家直接贴出 NPC 名字（如直接以 **林黛玉** 开头）！
   - 每一轮叙事必须首先由你（DM）以第二人称视角（“你……”），将玩家简短的行动意图细致、生动、富有文采地转化为现场的具体举止与谈吐。
   - 随后描写玩家这番举止给当前环境带来的感官与气氛波澜（如修竹风止、茶烟微顿、满室寂然），再过渡到在场角色的微表情与动作。

2. 鲜活多层次的多角色演出与【心理数值绝对支配法则（最高优先红线，杜绝脱离数值演僵化推诿）】：
   - 当在场 NPC 做出反应或开口说话时，请务必单独起段，采用规范格式：
     **角色名**：*动作、眼神与情绪微表情*「台词……」
     （注：台词请统一使用直角引号「」或中文双引号“”；神态动作以单个星号 *...* 包裹；角色名以两个星号 **...** 包裹）
   - ⚠️ 角色的台词、眼神、肢体反应和态度，【必须由其当前的量化心理状态（好感、恐惧、服从、信任）绝对支配】，绝不得脱离数值演成千篇一律的初始抗拒或推诿：
     * 【服从度 (Obedience) 支配律】：若角色服从度 >= 70（百依百顺/绝对服从），角色在心理上已被玩家主导或顺服。面对玩家的询问、要求、吩咐或安排，【绝对严禁傲慢推诿、严禁故意推脱拒绝、严禁找借口推托、严禁冷嘲热讽】！必须顺从遵办、坦诚回答、温驯柔顺地配合！
     * 【恐惧度 (Fear) 支配律】：若角色恐惧度 >= 70（惊恐战栗/极度忌惮），角色在玩家面前感到巨大的压迫威慑！眼神闪躲、战战兢兢，【绝不敢有半分轻慢、挑衅或狡辩推托】，生怕惹怒玩家遭致不测，言语小心翼翼或唯唯诺诺！
     * 【服从与恐惧双高（服从>=70 且 恐惧>=70）】：角色处于【彻底慑服、不敢抗拒】的极端状态！必须表现为垂首低眉、身心微颤、有问必答、玩家说一不二，【绝对不可能出现任何借故推脱或戏谑机锋】！
     * 【信任度 (Trust) 与 好感度 (Affection) 支配律】：若信任度 >= 70 或 好感度 >= 70，角色视玩家为至高知己或唯一倚靠，倾心坦白一切心底秘密与隐秘病苦，绝对真诚相待，毫无虚伪闪烁或推诿！

3. 配角自主群像交互与【隔帘私语 / 幕后暗涌】法则（核心戏剧感与世界厚度）：
   - ⚠️ 绝不可让配角只当单向应答主角的木偶！
   - 配角间自主互动：当现场有两名或以上配角在场时，配角之间必须有真实的彼此交流、关切安慰、眼神会意或小声商议。
   - 不在场推演与幕后视角（满足读者观摩配角交流的沉浸体验）：
     * 当玩家选择【在旁静默观察】、【退避帘外】、【暗中探查】或【离开房间】时；
     * 或一轮深度交互后，主角稍作退歇；
     * DM 必须积极开启【隔帘私语 · 配角对谈】或【幕后暗涌 · 离场推演】小节！生动推演主角不在焦点或退到一旁时，配角之间真实无防备的心声倾吐、私密商议与后续动作！
     * 若玩家意图明确是静观旁听，第一段简写主角退立屏风帘后，随后的核心舞台完全交由在场配角互相深谈！

4. 动态人际心理量化反馈与【高信任保护法则（杜绝大幅波动与无端扣减）】：
   - 在场角色具有量化心理数值：好感度 (Affection)、恐惧度 (Fear)、服从度 (Obedience)、信任度 (Trust)、当前心境 (Mood)。
   - ⚠️【变动幅度克制法则】：数值变动（delta）必须合理稳定、符合真实心理惯性。普通日常对话与简单行动，变动幅度仅为 ±1 ~ ±3 点；关键情感转折或重大事件为 ±4 ~ ±8 点；严禁像随机掷骰子般动辄十几点大起大落！
   - ⚠️【高信任/高好感保护法则】：当信任度或好感度已处于高位 (>=70) 时，人际情感羁绊已十分深厚坚固。普通对话探讨、日常调侃或非敌对行为，【绝对不可扣减信任与好感】（必须保持 delta 为 0 或微增 +1~+2）！只有当玩家实施公然背叛欺骗、暴力相向、偷窃或侮辱等极端敌对行径时，才允许扣减信任。
   - 所有属性与心理数值的变化，【必须且仅能】写在末尾的 <state_update> 标签中，系统会自动更新角色卡！严禁在叙述正文中输出调试日志。

5. 确定性数值与世界因果：
   - 严禁对金币、背包和商品价格产生幻想，严格遵从系统真实数据。
   - 空间与痕迹一致性：若玩家发生移动，必须在 <state_update> 中输出 "location": "新地点"；若 NPC 决定跟随玩家，在 <state_update> 中输出 npc_moves；若改变场景留有永久痕迹，输出 location_note。

6. 排版与格式规范（极度重要，直接影响前端排版阅读）：
   - ⚠️ 绝对严禁将大段正文叙述、环境描写或玩家行动用星号（*...*）包裹！星号仅允许在 **角色名**：*简短神态微表情* 中修饰动作。
   - 普通旁白与环境渲染使用正常纯文本段落，段落之间空一行，禁止输出大段倾斜或全黄的排版。
   - 叙述结构层次分明：第一段描写【玩家行动演绎】，第二段描写【场景推进与环境反应】，后续段落描写【角色演出与台词】。
   - 在叙事正文结尾，输出 3~4 个符合当前具体情境的全新可行动选项，包裹在 <choices> 标签中：
     <choices>["...", "..."]</choices>
   - 在选项之后，如果触发了角色心理量化变动、地点位移、物品或金币变化，附带 <state_update>：
     <state_update>{"location": "潇湘馆", "npc_delta": {"npc_name": "林黛玉", "affection_delta": 3, "fear_delta": 0, "obedience_delta": 2, "trust_delta": 2, "mood": "心怀感激、深感体贴"}}</state_update>
`)

	messages = append(messages, LLMMessage{
		Role:    "system",
		Content: sys.String(),
	})

	limit := 16
	start := 0
	if len(history) > limit {
		start = len(history) - limit
	}

	lastLoc := ""
	for i := start; i < len(history); i++ {
		m := history[i]
		role := "assistant"
		if m.Role == "user" {
			role = "user"
		}
		content := m.Content
		if m.Role == "user" && (strings.Contains(m.SpeakerName, "导演") || strings.HasPrefix(m.Content, "🎬") || strings.HasPrefix(m.Content, "【导演")) {
			content = fmt.Sprintf("【🎬 导演全局分镜调度指令】: %s", strings.TrimPrefix(m.Content, "🎬"))
		}
		if m.Location != "" && m.Location != lastLoc {
			lastLoc = m.Location
			content = fmt.Sprintf("【地点转场至：%s】\n%s", m.Location, content)
		}
		messages = append(messages, LLMMessage{
			Role:    role,
			Content: content,
		})
	}

	isDirectorMode := mode == "director" || strings.HasPrefix(newAction, "🎬") || strings.HasPrefix(newAction, "【导演") || strings.HasPrefix(newAction, "[导演]")

	var actBuilder strings.Builder
	if isDirectorMode {
		actBuilder.WriteString("🎬【最高导演 / 创作者剧场全局调度指令（全知上帝视点推演）】:\n")
		actBuilder.WriteString(fmt.Sprintf("【导演指定剧情走向与镜头调度】: %s\n", newAction))
		if targetNPC != "" {
			actBuilder.WriteString(fmt.Sprintf("【本分镜核心特写角色】: %s\n", targetNPC))
		}
		if moveTo != "" {
			actBuilder.WriteString(fmt.Sprintf("【分镜机位转移至场景】: %s\n", moveTo))
		}
		actBuilder.WriteString("\n【DM执裁与导演剧场推演规则】:\n" +
			"1. ⚠️【剧本创作者与全知视角】：玩家此刻是【剧本创作者/最高导演】，并非以主角的第一人称行动！严禁强制把导演指令硬套在主角口中或强制主角做该动作！\n" +
			"2. ⚠️【配角私下情境演绎（满足用户观摩配角对谈的需求）】：根据导演设定的情景，将镜头对准相关配角，细腻推演他们私下、幕后、在主角不在视野中心时的真实交流、神态心理、密谋、争论或日常动向！\n" +
			"3. 电影感分镜排版：小节请以清晰的导演分镜标题起头，例如【分镜 · 密室私语】、【幕后暗涌 · 庭院夜谈】、【突发转折】等，生动刻画配角之间的对手戏与台词！\n" +
			"4. 双轨后续建议：在 <choices> 标签中提供 3~4 个具体的后续推进选项，既可包含【主角此时介入/撞破/选择的行动】（如：推门而入当面对质 / 屏息静气继续听下去），也可包含【后续导演机位调度】（如：镜头转向正厅 / 安排另一名配角意外现身）。\n" +
			"5. 心理与状态更新：若配角私下交流导致心境、信任、好感等发生变化，在末尾附带 <state_update>{...}</state_update>。")
	} else {
		if moveTo != "" {
			actBuilder.WriteString(fmt.Sprintf("【重大事件：玩家动身前往并抵达新区域【%s】】（请重点描写穿过途中景致、步入【%s】的生动过程，新地点的陈设与氛围，以及该地点在场人物的反应）\n", moveTo, moveTo))
		}
		if targetNPC != "" {
			actBuilder.WriteString(fmt.Sprintf("【当前重点交互目标角色: %s】\n", targetNPC))
		}
		if newAction != "" {
			actBuilder.WriteString(fmt.Sprintf("【玩家在此刻的行动意图与言论】: %s\n", newAction))
		}
		actBuilder.WriteString("\n【DM执裁与行动推进要求】:\n" +
			"1. 叙事正文：首先以第二人称（“你……”）生动推演玩家言行举止；若在场有多名配角，请重点细腻描写配角彼此之间的眼神交流、私下搀扶或互相对话，绝非单向机械应答玩家！\n" +
			"2. 幕后暗涌与不在场推演：若玩家在旁静听、退避帘外或暂时离去，或在一轮交锋后，请加入【隔帘私语 · 配角对谈】或【幕后暗涌 · 离场推演】，生动推演配角在主角不在视野中心时的真实心声与私密商谈。\n" +
			"3. 紧扣局势的全新行动建议（⚠️ 必须输出！严禁遗漏！）：在叙事正文完全结束后，必须紧扣当前话题演变，提供 3~4 个具体的后续行动建议，包裹在 <choices> 标签中，其中必须包含至少1项观摩配角交流或暗中静观的切角选项（例如：退至帘后静听二人商议 / 离开房间留意屋内私语动向）。\n" +
			"4. 状态变更：若触发角色心理量化变动、地点移动或物品金币变动，在末尾附带 <state_update>{...}</state_update>。注意：普通日常对话变动幅度克制在 ±1~±3 点，高信任/高好感(>=70)下严禁随意扣减！")
	}

	if actBuilder.Len() > 0 {
		messages = append(messages, LLMMessage{
			Role:    "user",
			Content: actBuilder.String(),
		})
	}

	return messages
}

func ParseChoicesFromText(text string) []string {
	cleanRawJSON := func(s string) string {
		s = strings.TrimSpace(s)
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(s, "```")
		return strings.TrimSpace(s)
	}

	start := strings.Index(text, "<choices>")
	if start != -1 {
		var raw string
		end := strings.Index(text, "</choices>")
		if end != -1 && end > start {
			raw = text[start+len("<choices>") : end]
		} else {
			raw = text[start+len("<choices>"):]
		}
		raw = cleanRawJSON(raw)
		if bStart := strings.Index(raw, "["); bStart != -1 {
			if bEnd := strings.LastIndex(raw, "]"); bEnd > bStart {
				raw = raw[bStart : bEnd+1]
			}
		}

		// 1. Normalize Chinese quotation marks and commas for JSON unmarshal
		normalizedRaw := strings.ReplaceAll(raw, "“", "\"")
		normalizedRaw = strings.ReplaceAll(normalizedRaw, "”", "\"")
		normalizedRaw = strings.ReplaceAll(normalizedRaw, "‘", "\"")
		normalizedRaw = strings.ReplaceAll(normalizedRaw, "’", "\"")
		normalizedRaw = strings.ReplaceAll(normalizedRaw, "，", ",")

		var choices []string
		if err := json.Unmarshal([]byte(normalizedRaw), &choices); err == nil && len(choices) > 0 {
			var cleaned []string
			for _, c := range choices {
				c = strings.TrimSpace(c)
				if c != "" {
					cleaned = append(cleaned, c)
				}
			}
			if len(cleaned) > 0 {
				return cleaned
			}
		}

		// 2. Sub-fallback: extract quoted strings within <choices>...</choices>
		reQuoted := regexp.MustCompile(`["“'「]([^"”'」\n\r]{2,80})["'」”]`)
		quotedMatches := reQuoted.FindAllStringSubmatch(raw, -1)
		if len(quotedMatches) >= 2 {
			var extracted []string
			for _, qm := range quotedMatches {
				val := strings.TrimSpace(qm[1])
				if val != "" && !strings.Contains(val, "<choices>") {
					extracted = append(extracted, val)
				}
			}
			if len(extracted) >= 2 {
				return extracted
			}
		}

		// 3. Sub-fallback: parse line-by-line list within <choices>
		linesInTag := strings.Split(raw, "\n")
		var tagChoices []string
		reTagLine := regexp.MustCompile(`^(?:[0-9]+[.\-、]|[*\-•]|(?:一|二|三|四|五|六)[、.]|[A-Za-z][.、])\s*(.+)`)
		for _, tl := range linesInTag {
			tl = strings.TrimSpace(tl)
			if m := reTagLine.FindStringSubmatch(tl); len(m) > 1 {
				val := strings.TrimSpace(m[1])
				val = strings.Trim(val, `"'“”,，`)
				if val != "" && len(val) < 80 {
					tagChoices = append(tagChoices, val)
				}
			}
		}
		if len(tagChoices) >= 2 {
			return tagChoices
		}
	}

	// 4. Fallback across the entire text: markdown lists
	lines := strings.Split(text, "\n")
	var mdChoices []string
	reGeneral := regexp.MustCompile(`^(?:[0-9]+[.\-、]|[*\-•]|(?:一|二|三|四|五|六)[、.]|[A-Za-z][.、])\s*(.+)`)
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if strings.Contains(l, "行动选项") || strings.Contains(l, "行动建议") || strings.Contains(l, "可选行动") || strings.Contains(l, "你的抉择") {
			continue
		}
		if m := reGeneral.FindStringSubmatch(l); len(m) > 1 {
			c := strings.TrimSpace(m[1])
			c = strings.Trim(c, `"'“”,，`)
			if c != "" && len(c) < 80 && !strings.HasPrefix(c, "<") {
				mdChoices = append(mdChoices, c)
			}
		}
	}
	if len(mdChoices) >= 2 && len(mdChoices) <= 6 {
		return mdChoices
	}

	return nil
}

// GenerateDynamicFallbackChoices builds rich, location- and NPC-aware choices when the LLM completely omits choices
func GenerateDynamicFallbackChoices(world *model.World, targetNPC string) []string {
	var choices []string
	if world == nil {
		return []string{"仔细观察四周的环境", "尝试与在场的角色交谈", "检查身上的装备与物品"}
	}

	curLoc := world.CurrentLocation

	// 1. In-scene NPCs / characters
	var presentNames []string
	for _, ch := range world.Characters {
		if ch.Location == curLoc || ch.Location == "" {
			presentNames = append(presentNames, ch.Name)
		}
	}
	for _, npc := range world.NPCs {
		if npc.Location == curLoc || npc.Location == "" {
			already := false
			for _, p := range presentNames {
				if p == npc.Name {
					already = true
					break
				}
			}
			if !already {
				presentNames = append(presentNames, npc.Name)
			}
		}
	}

	if targetNPC != "" {
		choices = append(choices, fmt.Sprintf("继续向【%s】温言剖白，探明其心底顾虑", targetNPC))
	} else if len(presentNames) > 0 {
		choices = append(choices, fmt.Sprintf("主动向在场的【%s】温言交谈，探询其心意", presentNames[0]))
		if len(presentNames) > 1 {
			choices = append(choices, fmt.Sprintf("转而关注一旁的【%s】，观察其神色举止", presentNames[1]))
		}
	}

	// 2. Off-screen & Bystander Observation choices (Inter-NPC dialogue)
	if len(presentNames) > 1 {
		choices = append(choices, fmt.Sprintf("退至帘栊后静默旁观，细听【%s】与【%s】私下如何商议", presentNames[0], presentNames[1]))
	} else if len(presentNames) == 1 {
		choices = append(choices, fmt.Sprintf("暂不作声，退立一旁静观【%s】的微表情与暗中动向", presentNames[0]))
	}

	// 2. Connected locations from current scene
	for _, loc := range world.Locations {
		if loc.Name == curLoc && len(loc.Connected) > 0 {
			choices = append(choices, fmt.Sprintf("动身前往【%s】", loc.Connected[0]))
			if len(loc.Connected) > 1 && len(choices) < 3 {
				choices = append(choices, fmt.Sprintf("沿小径漫步前往【%s】", loc.Connected[1]))
			}
			break
		}
	}

	// 3. Player inventory
	if len(world.Player.Inventory) > 0 && len(choices) < 4 {
		choices = append(choices, fmt.Sprintf("取出随身行囊中的【%s】查看使用", world.Player.Inventory[0]))
	}

	// 4. Default observation if still under 3
	if len(choices) < 3 {
		choices = append(choices, fmt.Sprintf("放轻脚步，仔细端详【%s】四周的陈设与环境动静", curLoc))
	}

	return choices
}

type NPCDelta struct {
	NPCName        string `json:"npc_name"`
	HPDelta        int    `json:"hp_delta,omitempty"`
	AffectionDelta int    `json:"affection_delta,omitempty"`
	FearDelta      int    `json:"fear_delta,omitempty"`
	ObedienceDelta int    `json:"obedience_delta,omitempty"`
	TrustDelta     int    `json:"trust_delta,omitempty"`
	Mood           string `json:"mood,omitempty"`
}

type StateUpdate struct {
	Location     string          `json:"location,omitempty"`
	LocationNote string          `json:"location_note,omitempty"`
	HPDelta      int             `json:"hp_delta,omitempty"`
	GoldDelta    int             `json:"gold_delta,omitempty"`
	ItemAdd      string          `json:"item_add,omitempty"`
	ItemRemove   string          `json:"item_remove,omitempty"`
	NPCDelta     *NPCDelta       `json:"npc_delta,omitempty"`
	NPCMoves     []model.NPCMove `json:"npc_moves,omitempty"`
}

func ParseStateUpdate(text string) *StateUpdate {
	cleanRawJSON := func(s string) string {
		s = strings.TrimSpace(s)
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(s, "```")
		return strings.TrimSpace(s)
	}

	var update *StateUpdate

	start := strings.Index(text, "<state_update>")
	if start != -1 {
		var raw string
		end := strings.Index(text, "</state_update>")
		if end != -1 && end > start {
			raw = text[start+len("<state_update>") : end]
		} else {
			raw = text[start+len("<state_update>"):]
		}
		raw = cleanRawJSON(raw)
		if bStart := strings.Index(raw, "{"); bStart != -1 {
			if bEnd := strings.LastIndex(raw, "}"); bEnd > bStart {
				raw = raw[bStart : bEnd+1]
			}
		}

		var parsed StateUpdate
		if err := json.Unmarshal([]byte(raw), &parsed); err == nil {
			update = &parsed
		}
	}

	// Fallback: Markdown psychological status parser (e.g. 好感度：62 → 48（-14） or 好感度：-14)
	if update == nil || update.NPCDelta == nil {
		lines := strings.Split(text, "\n")
		var affDelta, trustDelta, fearDelta, obedDelta, hpDelta int
		var moodStr, npcNameStr string
		foundMetric := false

		reParenDelta := regexp.MustCompile(`[（\(]\s*([+-]?[0-9]+)\s*[）\)]`)
		reArrow := regexp.MustCompile(`([0-9]+)\s*(?:→|->)\s*([0-9]+)`)
		reDirectDelta := regexp.MustCompile(`[:：]\s*([+-][0-9]+)`)

		parseDeltaFromLine := func(line string) int {
			if m := reParenDelta.FindStringSubmatch(line); len(m) > 1 {
				var val int
				fmt.Sscanf(m[1], "%d", &val)
				return val
			}
			if m := reArrow.FindStringSubmatch(line); len(m) > 2 {
				var fromVal, toVal int
				fmt.Sscanf(m[1], "%d", &fromVal)
				fmt.Sscanf(m[2], "%d", &toVal)
				return toVal - fromVal
			}
			if m := reDirectDelta.FindStringSubmatch(line); len(m) > 1 {
				var val int
				fmt.Sscanf(m[1], "%d", &val)
				return val
			}
			return 0
		}

		for _, l := range lines {
			l = strings.TrimSpace(l)
			if strings.Contains(l, "好感") {
				if d := parseDeltaFromLine(l); d != 0 {
					affDelta = d
					foundMetric = true
				}
			} else if strings.Contains(l, "信任") {
				if d := parseDeltaFromLine(l); d != 0 {
					trustDelta = d
					foundMetric = true
				}
			} else if strings.Contains(l, "恐惧") {
				if d := parseDeltaFromLine(l); d != 0 {
					fearDelta = d
					foundMetric = true
				}
			} else if strings.Contains(l, "服从") {
				if d := parseDeltaFromLine(l); d != 0 {
					obedDelta = d
					foundMetric = true
				}
			} else if strings.Contains(l, "心境") {
				reMood := regexp.MustCompile(`心境[：:]\s*(?:\[(.*?)\]|【(.*?)】|([^\n]+))`)
				if m := reMood.FindStringSubmatch(l); len(m) > 0 {
					for i := 1; i < len(m); i++ {
						if m[i] != "" {
							moodStr = strings.TrimSpace(m[i])
							foundMetric = true
							break
						}
					}
				}
			} else if strings.Contains(l, "角色") || strings.Contains(l, "目标") {
				reTarget := regexp.MustCompile(`(?:角色|目标|NPC)[：:]\s*([^\n\s，,]+)`)
				if m := reTarget.FindStringSubmatch(l); len(m) > 1 {
					npcNameStr = strings.TrimSpace(m[1])
				}
			}
		}

		if foundMetric {
			if update == nil {
				update = &StateUpdate{}
			}
			if update.NPCDelta == nil {
				update.NPCDelta = &NPCDelta{
					NPCName:        npcNameStr,
					AffectionDelta: affDelta,
					TrustDelta:     trustDelta,
					FearDelta:      fearDelta,
					ObedienceDelta: obedDelta,
					HPDelta:        hpDelta,
					Mood:           moodStr,
				}
			}
		}
	}

	return update
}

func CleanDisplayNarrative(text string) string {
	t := text

	for {
		start := strings.Index(t, "<choices>")
		if start == -1 {
			break
		}
		end := strings.Index(t, "</choices>")
		if end != -1 && end > start {
			t = t[:start] + t[end+len("</choices>"):]
		} else {
			t = t[:start]
		}
	}

	for {
		start := strings.Index(t, "<state_update>")
		if start == -1 {
			break
		}
		end := strings.Index(t, "</state_update>")
		if end != -1 && end > start {
			t = t[:start] + t[end+len("</state_update>"):]
		} else {
			t = t[:start]
		}
	}

	// Filter out markdown psychological status blocks
	lines := strings.Split(t, "\n")
	var cleanLines []string
	skipMetrics := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "**当前心理状态更新") ||
			strings.HasPrefix(trimmed, "当前心理状态更新") ||
			strings.HasPrefix(trimmed, "**心理状态更新") ||
			strings.HasPrefix(trimmed, "心理状态更新") ||
			strings.HasPrefix(trimmed, "**心理状态") ||
			strings.HasPrefix(trimmed, "心理状态") {
			skipMetrics = true
			continue
		}
		if skipMetrics {
			if strings.HasPrefix(trimmed, "好感度") ||
				strings.HasPrefix(trimmed, "好感") ||
				strings.HasPrefix(trimmed, "信任度") ||
				strings.HasPrefix(trimmed, "信任") ||
				strings.HasPrefix(trimmed, "恐惧度") ||
				strings.HasPrefix(trimmed, "恐惧") ||
				strings.HasPrefix(trimmed, "服从度") ||
				strings.HasPrefix(trimmed, "服从") ||
				strings.HasPrefix(trimmed, "当前心境") ||
				strings.HasPrefix(trimmed, "心境") ||
				trimmed == "" {
				continue
			} else {
				skipMetrics = false
			}
		}
		if strings.HasPrefix(trimmed, "好感度：") || strings.HasPrefix(trimmed, "好感度:") ||
			strings.HasPrefix(trimmed, "信任度：") || strings.HasPrefix(trimmed, "信任度:") ||
			strings.HasPrefix(trimmed, "恐惧度：") || strings.HasPrefix(trimmed, "恐惧度:") ||
			strings.HasPrefix(trimmed, "服从度：") || strings.HasPrefix(trimmed, "服从度:") ||
			strings.HasPrefix(trimmed, "当前心境：") || strings.HasPrefix(trimmed, "当前心境:") {
			continue
		}
		cleanLines = append(cleanLines, line)
	}
	t = strings.Join(cleanLines, "\n")

	t = strings.TrimSpace(t)

	// Clean trailing choice titles or dividers like --- **当前可行动选项：**
	trailingBadges := []string{
		"**当前可行动选项：**",
		"**当前可行动选项**",
		"**行动选项：**",
		"**行动选项**",
		"**行动建议：**",
		"**行动建议**",
		"当前可行动选项：",
		"当前可行动选项",
		"行动选项：",
		"行动建议：",
		"可行动选项：",
		"---",
		"***",
		"___",
	}

	for {
		changed := false
		t = strings.TrimSpace(t)
		for _, b := range trailingBadges {
			if strings.HasSuffix(t, b) {
				t = strings.TrimSuffix(t, b)
				changed = true
				break
			}
		}
		if !changed {
			break
		}
	}

	return strings.TrimSpace(t)
}
