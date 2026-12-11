package ai.corpdock.dockbridge.engine

import android.accessibilityservice.AccessibilityService
import android.view.accessibility.AccessibilityNodeInfo
import ai.corpdock.dockbridge.config.LogBus
import ai.corpdock.dockbridge.model.RawCommandItem
import ai.corpdock.dockbridge.model.RuleConfig
import com.google.gson.Gson
import kotlinx.coroutines.delay

/**
 * Extended WorkTool-compatible command handlers for WeCom 5.0.x:
 * Media/WeDrive (218, 208, 209), Recall (226), Group Mgmt (206, 207, 219, 239, 243, 245),
 * Contacts/CRM (213, 220, 225, 234, 236), Utilities & Queries (221, 235, 237, 511, 512).
 */
class WeComExtendedExecutor(
    private val service: AccessibilityService,
    private val core: WeComExecutor,
    private val ruleProvider: () -> RuleConfig
) {
    private val gson = Gson()

    fun registerAll(registry: CommandRegistry) {
        registry.register(206) { createExternalGroup(it) }
        registry.register(207) { modifyGroupInfo(it) }
        registry.register(208) { sendWeDriveAsset(it, "图片") }
        registry.register(209) { sendWeDriveAsset(it, "文件") }
        registry.register(213) { addOrUpdateFriend(it) }
        registry.register(218) { sendMediaOrFile(it) }
        registry.register(219) { dissolveGroup(it) }
        registry.register(220) { addFriendFromGroup(it) }
        registry.register(221) { addTodo(it) }
        registry.register(225) { modifyGroupMemberRemark(it) }
        registry.register(226) { recallMessage(it) }
        registry.register(234) { deleteContact(it, onlyOneWay = false) }
        registry.register(235) { clickChatRecommendation(it) }
        registry.register(236) { deleteContact(it, onlyOneWay = true) }
        registry.register(237) { cleanStorage() }
        registry.register(239) { generateGroupQrCode(it) }
        registry.register(243) { joinGroupByQrUrl(it) }
        registry.register(245) { modifyMyGroupNickname(it) }
        registry.register(511) { queryMeetings() }
        registry.register(512) { queryGroupMembers(it) }
    }

    /**
     * WorkTool type=218: download fileUrl/imageBase64 to MediaStore and push via chat '+' -> Album/File.
     */
    private suspend fun sendMediaOrFile(item: RawCommandItem): Pair<Boolean, String> {
        if (item.titleList.isEmpty()) return false to "titleList 为空"
        val saved = MediaHelper.saveRemoteOrBase64(
            service.applicationContext,
            item.fileUrl,
            item.imageBase64,
            item.fileType,
            item.objectName
        )
        if (!saved.ok) return false to saved.error

        val rule = ruleProvider()
        for (target in item.titleList) {
            core.ensureWeComForeground(rule)
            if (!core.openRoomDirectOrSearch(target, rule)) {
                return false to "未能打开目标会话: $target"
            }
            delay(rule.polling.postClickDelayMs)
            val chatRoot = service.rootInActiveWindow ?: return false to "无法获取聊天窗口"
            if (!tapChatPlusButton(chatRoot, rule)) {
                return false to "未找到聊天底部 '+' 更多功能按钮"
            }
            delay(800)

            val panelRoot = service.rootInActiveWindow ?: return false to "未打开底部功能面板"
            val entryTexts = if (saved.isAlbumMedia) listOf("图片", "相册", "照片") else listOf("文件")
            var entryNode = core.findFirstByTexts(panelRoot, entryTexts)
                ?: core.findFirstByContentDesc(panelRoot, entryTexts)
            if (entryNode == null && !saved.isAlbumMedia) {
                // WeCom 5.0.16 puts '文件' on page 2 of the '+' panel — swipe left once
                val dm = service.resources.displayMetrics
                HumanGesture.swipeHuman(
                    service,
                    dm.widthPixels * 0.85f, dm.heightPixels * 0.78f,
                    dm.widthPixels * 0.15f, dm.heightPixels * 0.78f
                )
                delay(700)
                val page2 = service.rootInActiveWindow ?: panelRoot
                entryNode = core.findFirstByTexts(page2, entryTexts)
                    ?: core.findFirstByContentDesc(page2, entryTexts)
            }
            if (entryNode == null) {
                return false to "未在功能面板找到 ${entryTexts.first()} 入口"
            }
            HumanGesture.tapNodeOrBounds(service, entryNode)
            delay(1000)

            val pickerRoot = service.rootInActiveWindow ?: return false to "未打开媒体选择器"
            if (saved.isAlbumMedia) {
                val hasScanTile = !pickerRoot.findAccessibilityNodeInfosByText("扫描文档").isNullOrEmpty()
                val checkboxes = core.findNodesByClass(pickerRoot, listOf("android.widget.CheckBox"))
                if (checkboxes.isNotEmpty()) {
                    HumanGesture.tapNodeOrBounds(service, checkboxes.first())
                } else {
                    val dm = service.resources.displayMetrics
                    val thumbs = core.findNodesByClass(pickerRoot, listOf("android.widget.ImageView")).filter { node ->
                        val r = android.graphics.Rect()
                        node.getBoundsInScreen(r)
                        r.top > 180 && r.width() in 180..420 && r.height() in 180..420 &&
                            (!hasScanTile || r.left > dm.widthPixels * 0.2f || r.top > 520)
                    }
                    val firstPhoto = thumbs.firstOrNull()
                        ?: return false to "未在相册中找到待发图片"
                    val pr = android.graphics.Rect()
                    firstPhoto.getBoundsInScreen(pr)
                    // Tap the top-right checkmark circle of the first real photo tile directly
                    HumanGesture.tapPoint(service, pr.right - 48f, pr.top + 48f)
                }
                delay(600)
            } else {
                val fileHit = pickerRoot.findAccessibilityNodeInfosByText(saved.fileName)?.firstOrNull()
                    ?: pickerRoot.findAccessibilityNodeInfosByText("手机文件")?.firstOrNull()
                    ?: return false to "未在文件列表中定位到 ${saved.fileName}"
                HumanGesture.tapNodeOrBounds(service, fileHit)
                delay(500)
            }

            val confirmRoot = service.rootInActiveWindow ?: pickerRoot
            val sendBtn = findTextContains(confirmRoot, listOf("发送", "确定", "Send"))
                ?: return false to "未找到媒体发送确认按钮"
            HumanGesture.tapNodeOrBounds(service, sendBtn)
            delay(800)

            if (item.extraText.isNotBlank()) {
                val (ok, err) = core.sendTextCommand(item.copy(type = 203, titleList = listOf(target), receivedContent = item.extraText))
                if (!ok) return false to "媒体已发但附言失败: $err"
            }
            LogBus.append("已发送媒体 [${saved.fileName}] 至 [$target]")
            core.navigateBackToHome(rule)
        }
        return true to gson.toJson(mapOf("fileName" to saved.fileName, "targets" to item.titleList))
    }

    /**
     * WorkTool type=208/209: push WeDrive image or file via chat '+' -> 微盘.
     */
    private suspend fun sendWeDriveAsset(item: RawCommandItem, kind: String): Pair<Boolean, String> {
        if (item.titleList.isEmpty() || item.objectName.isBlank()) {
            return false to "titleList 或 objectName（微盘文件名）为空"
        }
        val rule = ruleProvider()
        for (target in item.titleList) {
            core.ensureWeComForeground(rule)
            if (!core.openRoomDirectOrSearch(target, rule)) return false to "未能打开目标会话: $target"
            delay(rule.polling.postClickDelayMs)
            val root = service.rootInActiveWindow ?: return false to "无法获取聊天窗口"
            if (!tapChatPlusButton(root, rule)) {
                return false to "未找到聊天底部 '+' 按钮"
            }
            delay(800)
            val panel = service.rootInActiveWindow ?: return false to "未打开功能面板"
            val driveEntry = core.findFirstByTexts(panel, listOf("微盘"))
                ?: return false to "未找到微盘入口"
            HumanGesture.tapNodeOrBounds(service, driveEntry)
            delay(1000)

            val driveRoot = service.rootInActiveWindow ?: return false to "未进入微盘页面"
            val hit = driveRoot.findAccessibilityNodeInfosByText(item.objectName)?.firstOrNull()
                ?: return false to "微盘中未找到${kind}: ${item.objectName}"
            HumanGesture.tapNodeOrBounds(service, hit)
            delay(500)
            val sendBtn = findTextContains(service.rootInActiveWindow ?: driveRoot, listOf("发送", "确定"))
                ?: return false to "未找到微盘发送按钮"
            HumanGesture.tapNodeOrBounds(service, sendBtn)
            delay(700)
            core.navigateBackToHome(rule)
        }
        return true to gson.toJson(mapOf("weDriveAsset" to item.objectName, "kind" to kind))
    }

    /**
     * WorkTool type=226: recall a recently sent message by long-pressing matching text bubble -> 撤回.
     */
    private suspend fun recallMessage(item: RawCommandItem): Pair<Boolean, String> {
        val target = item.titleList.firstOrNull()?.ifBlank { item.groupName } ?: item.groupName
        val content = item.originalContent.ifBlank { item.receivedContent }.trim()
        if (target.isBlank() || content.isBlank()) {
            return false to "titleList/groupName 或 originalContent 为空"
        }
        val rule = ruleProvider()
        core.ensureWeComForeground(rule)
        if (!core.openRoomDirectOrSearch(target, rule)) return false to "未能打开会话: $target"
        delay(rule.polling.postClickDelayMs)

        val chatRoot = service.rootInActiveWindow ?: return false to "无法获取聊天窗口"
        val matches = chatRoot.findAccessibilityNodeInfosByText(content)
            ?.filter { node ->
                val cls = node.className?.toString() ?: ""
                cls != "android.widget.EditText" && cls != "android.widget.SearchView"
            }
        val bubble = matches?.lastOrNull()
            ?: return false to "当前聊天屏未找到待撤回消息: $content"
        HumanGesture.longPressNodeOrBounds(service, bubble, 900L)
        delay(700)

        val menuRoot = service.rootInActiveWindow ?: return false to "长按菜单未弹出"
        val recallBtn = core.findFirstByTexts(menuRoot, listOf("撤回"))
            ?: return false to "长按菜单中无“撤回”选项（可能超过2分钟或非本人消息）"
        HumanGesture.tapNodeOrBounds(service, recallBtn)
        delay(500)

        val dlgRoot = service.rootInActiveWindow
        if (dlgRoot != null) {
            core.findFirstByTexts(dlgRoot, listOf("确定", "撤回"))?.let {
                HumanGesture.tapNodeOrBounds(service, it)
                delay(400)
            }
        }
        core.navigateBackToHome(rule)
        return true to gson.toJson(mapOf("recalled" to content, "target" to target))
    }

    /**
     * WorkTool type=512: query group member list via chat top-right More (o8e).
     */
    private suspend fun queryGroupMembers(item: RawCommandItem): Pair<Boolean, String> {
        val target = item.groupName.ifBlank { item.titleList.firstOrNull().orEmpty() }.trim()
        if (target.isEmpty()) return false to "groupName 为空"
        val rule = ruleProvider()
        core.ensureWeComForeground(rule)
        if (!openGroupSettings(target, rule)) return false to "未能进入群设置页: $target"

        val settingsRoot = service.rootInActiveWindow ?: return false to "无法获取群设置窗口"
        val rawTexts = core.collectTexts(settingsRoot)
        val systemLabels = setOf(
            "聊天信息", "群聊信息", "群聊名称", "群二维码", "群公告", "群管理", "群备注",
            "查找聊天记录", "消息免打扰", "置顶聊天", "保存到通讯录", "我在本群的昵称",
            "清空聊天记录", "退出群聊", "解散群聊", "未命名", "外部群", "添加", "移除", "更多",
            "查看更多群成员", "全部群成员", "备注", "文件", "图片/视频", "链接", "小程序", "语音", "聊天记录"
        )
        val members = rawTexts
            .filter { t ->
                t.length in 1..28 &&
                    t != target &&
                    !t.matches(Regex("^\\d+人$")) &&
                    !systemLabels.any { lbl -> t == lbl || t.startsWith("群成员") || t.startsWith("查看") } &&
                    !t.startsWith("由微信") && !t.startsWith("该群由微信") && !t.startsWith("此群") &&
                    t != "＠微信" && t != "@微信"
            }
            .distinct()
            .take(50)

        core.navigateBackToHome(rule)
        return true to gson.toJson(mapOf("groupName" to target, "count" to members.size, "members" to members))
    }

    /**
     * WorkTool type=511: query upcoming WeCom meetings via home '会议' (ip5) shortcut.
     */
    private suspend fun queryMeetings(): Pair<Boolean, String> {
        val rule = ruleProvider()
        core.ensureWeComForeground(rule)
        core.navigateBackToHome(rule)
        val root = service.rootInActiveWindow ?: return false to "无法获取企微首页"
        val meetingBtn = core.findFirstByIds(root, listOf("com.tencent.wework:id/ip5"))
            ?: core.findFirstByTexts(root, listOf("会议"))
            ?: return false to "未找到首页“会议”入口"
        HumanGesture.tapNodeOrBounds(service, meetingBtn)
        delay(1000)

        val meetRoot = service.rootInActiveWindow ?: return false to "未进入会议页面"
        val items = core.collectTexts(meetRoot)
            .filter { it.length in 2..60 && it !in setOf("会议", "加入会议", "快速会议", "预定会议", "历史会议") }
            .distinct()
            .take(30)
        core.navigateBackToHome(rule)
        return true to gson.toJson(mapOf("meetings" to items, "count" to items.size))
    }

    /**
     * WorkTool type=221: create a WeCom Todo via home '待办' (o4o) shortcut.
     */
    private suspend fun addTodo(item: RawCommandItem): Pair<Boolean, String> {
        val content = item.receivedContent.ifBlank { item.objectName }.trim()
        if (content.isEmpty()) return false to "receivedContent（待办内容）为空"
        val rule = ruleProvider()
        core.ensureWeComForeground(rule)
        core.navigateBackToHome(rule)
        val root = service.rootInActiveWindow ?: return false to "无法获取企微首页"
        val todoBtn = core.findFirstByIds(root, listOf("com.tencent.wework:id/o4o"))
            ?: core.findFirstByTexts(root, listOf("待办"))
            ?: return false to "未找到首页“待办”入口"
        HumanGesture.tapNodeOrBounds(service, todoBtn)
        delay(900)

        val todoRoot = service.rootInActiveWindow ?: return false to "未进入待办页面"
        val newBtn = core.findFirstByTexts(todoRoot, listOf("新建待办", "添加待办", "新建"))
            ?: core.findFirstByContentDesc(todoRoot, listOf("新建", "添加", "创建"))
            ?: core.findFirstByIds(todoRoot, listOf("com.tencent.wework:id/o8e"))
            ?: return false to "未找到新建待办按钮"
        HumanGesture.tapNodeOrBounds(service, newBtn)
        delay(700)

        val editRoot = service.rootInActiveWindow ?: return false to "未打开待办编辑框"
        val input = core.findFirstByClass(editRoot, "android.widget.EditText")
            ?: return false to "未找到待办输入框"
        if (!core.inputTextWithFallback(input, content)) return false to "写入待办内容失败"
        delay(400)
        val saveBtn = core.findFirstByTexts(service.rootInActiveWindow ?: editRoot, listOf("保存", "完成", "确定"))
            ?: return false to "未找到保存待办按钮"
        HumanGesture.tapNodeOrBounds(service, saveBtn)
        delay(600)
        core.navigateBackToHome(rule)
        return true to gson.toJson(mapOf("todo" to content))
    }

    /**
     * WorkTool type=206: create external group via home '+' (o8e) -> 发起群聊.
     */
    private suspend fun createExternalGroup(item: RawCommandItem): Pair<Boolean, String> {
        val members = item.selectList.ifEmpty { item.nameList }
        if (members.isEmpty()) return false to "selectList（初始群成员）为空"
        val rule = ruleProvider()
        core.ensureWeComForeground(rule)
        core.navigateBackToHome(rule)
        val root = service.rootInActiveWindow ?: return false to "无法获取企微首页"
        val quickBtn = core.findFirstByIds(root, listOf("com.tencent.wework:id/o8e"))
            ?: core.findFirstByContentDesc(root, listOf("快捷操作", "更多"))
            ?: return false to "未找到首页右上角快捷操作按钮"
        HumanGesture.tapNodeOrBounds(service, quickBtn)
        delay(600)
        val menu = service.rootInActiveWindow ?: return false to "快捷菜单未打开"
        val startGroup = core.findFirstByTexts(menu, listOf("发起群聊", "创建群聊"))
            ?: return false to "未找到“发起群聊”菜单项"
        HumanGesture.tapNodeOrBounds(service, startGroup)
        delay(900)

        var pickedCount = 0
        for (member in members) {
            val pickRoot = service.rootInActiveWindow ?: break
            // WeCom 5.0.16 '发起群聊' hides the search input behind the top-right magnifying glass (o8p)
            var searchEdit = core.findFirstByIds(pickRoot, rule.selectors.searchInputIds)
                ?: core.findFirstByClass(pickRoot, "android.widget.EditText")
                ?: core.findFirstByClass(pickRoot, "android.widget.SearchView")
            if (searchEdit == null) {
                val searchIcon = core.findFirstByIds(pickRoot, listOf("com.tencent.wework:id/o8p"))
                    ?: core.findFirstByContentDesc(pickRoot, listOf("搜索", "Search"))
                if (searchIcon != null) {
                    HumanGesture.tapNodeOrBounds(service, searchIcon)
                    delay(600)
                    val sRoot = service.rootInActiveWindow ?: break
                    searchEdit = core.findFirstByIds(sRoot, rule.selectors.searchInputIds)
                        ?: core.findFirstByClass(sRoot, "android.widget.EditText")
                        ?: core.findFirstByClass(sRoot, "android.widget.SearchView")
                }
            }
            if (searchEdit == null) continue
            core.inputTextWithFallback(searchEdit, member)
            delay(800)

            val resRoot = service.rootInActiveWindow ?: break
            val hit = resRoot.findAccessibilityNodeInfosByText(member)?.firstOrNull { node ->
                val cls = node.className?.toString() ?: ""
                val txt = node.text?.toString()?.trim().orEmpty()
                cls != "android.widget.EditText" && cls != "android.widget.SearchView" && txt.contains(member)
            }
            if (hit != null) {
                HumanGesture.tapNodeOrBounds(service, hit)
                pickedCount++
                delay(500)
            }
        }
        if (pickedCount == 0) {
            core.navigateBackToHome(rule)
            return false to "未在搜索结果中匹配到任何目标成员: $members"
        }

        val doneBtn = findTextContains(service.rootInActiveWindow ?: return false to "窗口丢失", listOf("确定", "完成"))
            ?: return false to "未找到创建群聊确认按钮"
        HumanGesture.tapNodeOrBounds(service, doneBtn)
        delay(1200)

        if (item.groupName.isNotBlank() || item.groupAnnouncement.isNotBlank()) {
            modifyGroupInfo(
                item.copy(
                    type = 207,
                    groupName = "",
                    newGroupName = item.groupName,
                    newGroupAnnouncement = item.groupAnnouncement
                )
            )
        } else {
            core.navigateBackToHome(rule)
        }
        return true to gson.toJson(mapOf("createdGroup" to item.groupName, "members" to members))
    }

    /**
     * WorkTool type=207: modify group name, remark, announcement, or add/remove members.
     */
    private suspend fun modifyGroupInfo(item: RawCommandItem): Pair<Boolean, String> {
        val rule = ruleProvider()
        core.ensureWeComForeground(rule)
        val target = item.groupName.trim()
        if (target.isNotEmpty()) {
            if (!openGroupSettings(target, rule)) return false to "未能进入群设置页: $target"
        } else {
            val curRoot = service.rootInActiveWindow ?: return false to "无法获取当前群窗口"
            val more = core.findFirstByIds(curRoot, listOf("com.tencent.wework:id/o8e"))
                ?: core.findFirstByContentDesc(curRoot, listOf("更多", "聊天信息"))
                ?: return false to "未找到群设置按钮"
            HumanGesture.tapNodeOrBounds(service, more)
            delay(800)
        }

        val updated = mutableListOf<String>()
        if (item.newGroupName.isNotBlank()) {
            if (editSimpleTextSetting("群聊名称", item.newGroupName)) updated.add("newGroupName")
        }
        if (item.groupRemark.isNotBlank()) {
            if (editSimpleTextSetting("群备注", item.groupRemark)) updated.add("groupRemark")
        }
        if (item.newGroupAnnouncement.isNotBlank()) {
            if (editSimpleTextSetting("群公告", item.newGroupAnnouncement, listOf("发布", "确定", "保存"))) {
                updated.add("newGroupAnnouncement")
            }
        }
        if (item.selectList.isNotEmpty()) {
            val sRoot = service.rootInActiveWindow
            val addBtn = sRoot?.let {
                core.findFirstByContentDesc(it, listOf("添加成员", "添加"))
                    ?: core.findFirstByTexts(it, listOf("添加成员"))
            }
            if (addBtn != null) {
                HumanGesture.tapNodeOrBounds(service, addBtn)
                delay(700)
                for (m in item.selectList) {
                    val pRoot = service.rootInActiveWindow ?: break
                    core.findFirstByClass(pRoot, "android.widget.EditText")?.let {
                        core.inputTextWithFallback(it, m)
                        delay(600)
                    }
                    service.rootInActiveWindow?.findAccessibilityNodeInfosByText(m)?.firstOrNull {
                        it.className?.toString() != "android.widget.EditText"
                    }?.let {
                        HumanGesture.tapNodeOrBounds(service, it)
                        delay(400)
                    }
                }
                service.rootInActiveWindow?.let { r ->
                    findTextContains(r, listOf("确定", "完成"))?.let { HumanGesture.tapNodeOrBounds(service, it) }
                }
                delay(700)
                updated.add("added:${item.selectList.size}")
            }
        }
        if (item.removeList.isNotEmpty()) {
            val sRoot = service.rootInActiveWindow
            val rmBtn = sRoot?.let {
                core.findFirstByContentDesc(it, listOf("移除成员", "删除成员", "移除"))
                    ?: core.findFirstByTexts(it, listOf("移除成员"))
            }
            if (rmBtn != null) {
                HumanGesture.tapNodeOrBounds(service, rmBtn)
                delay(700)
                for (m in item.removeList) {
                    service.rootInActiveWindow?.findAccessibilityNodeInfosByText(m)?.firstOrNull()?.let {
                        HumanGesture.tapNodeOrBounds(service, it)
                        delay(400)
                    }
                }
                service.rootInActiveWindow?.let { r ->
                    findTextContains(r, listOf("移出", "确定", "删除"))?.let { HumanGesture.tapNodeOrBounds(service, it) }
                }
                delay(700)
                updated.add("removed:${item.removeList.size}")
            }
        }

        core.navigateBackToHome(rule)
        if (updated.isEmpty()) return false to "未匹配到任何可修改的群设置项"
        return true to gson.toJson(mapOf("groupName" to target, "updated" to updated))
    }

    /**
     * WorkTool type=219: dissolve group via group settings -> scroll -> 解散群聊 -> 确定.
     */
    private suspend fun dissolveGroup(item: RawCommandItem): Pair<Boolean, String> {
        val target = item.groupName.trim()
        if (target.isEmpty()) return false to "groupName 为空"
        val rule = ruleProvider()
        core.ensureWeComForeground(rule)
        if (!openGroupSettings(target, rule)) return false to "未能进入群设置页: $target"

        val btn = scrollAndFindText(listOf("解散群聊", "退出群聊"), maxScrolls = 4)
            ?: return false to "未找到“解散群聊”按钮（需群主权限）"
        HumanGesture.tapNodeOrBounds(service, btn)
        delay(600)
        val dlg = service.rootInActiveWindow
        val confirm = dlg?.let { core.findFirstByTexts(it, listOf("解散", "确定", "退出")) }
            ?: return false to "未找到解散确认弹窗按钮"
        HumanGesture.tapNodeOrBounds(service, confirm)
        delay(800)
        core.navigateBackToHome(rule)
        return true to gson.toJson(mapOf("dissolved" to target))
    }

    /**
     * WorkTool type=239: open group QR code page and return Base64 PNG screenshot.
     */
    private suspend fun generateGroupQrCode(item: RawCommandItem): Pair<Boolean, String> {
        val target = item.groupName.ifBlank { item.titleList.firstOrNull().orEmpty() }.trim()
        if (target.isEmpty()) return false to "groupName 为空"
        val rule = ruleProvider()
        core.ensureWeComForeground(rule)
        if (!openGroupSettings(target, rule)) return false to "未能进入群设置页: $target"

        val qrEntry = scrollAndFindText(listOf("群二维码", "群二维码名片", "二维码"), maxScrolls = 2)
            ?: return false to "未在群设置中找到“群二维码”入口（微信用户创建的外部群可能不支持企微端生成群活码）"
        HumanGesture.tapNodeOrBounds(service, qrEntry)
        delay(1200)

        val b64 = ScreenCaptureHelper.captureBase64Png(service)
            ?: return false to "群二维码截屏失败（Android 11+ 无障碍截屏不可用）"
        core.navigateBackToHome(rule)
        return true to gson.toJson(mapOf("groupName" to target, "qrBase64Length" to b64.length, "qrBase64" to b64))
    }

    /**
     * WorkTool type=243: download QR image URL to MediaStore -> home '+' -> 扫一扫 -> 相册 -> 加入群聊.
     */
    private suspend fun joinGroupByQrUrl(item: RawCommandItem): Pair<Boolean, String> {
        val url = item.fileUrl.ifBlank { item.receivedContent }.trim()
        if (url.isEmpty() && item.imageBase64.isBlank()) return false to "fileUrl（群二维码链接）为空"
        val saved = MediaHelper.saveRemoteOrBase64(service.applicationContext, url, item.imageBase64, "image", "qr_${System.currentTimeMillis()}.png")
        if (!saved.ok) return false to saved.error

        val rule = ruleProvider()
        core.ensureWeComForeground(rule)
        core.navigateBackToHome(rule)
        val root = service.rootInActiveWindow ?: return false to "无法获取首页"
        val quickBtn = core.findFirstByIds(root, listOf("com.tencent.wework:id/o8e"))
            ?: return false to "未找到右上角快捷操作按钮"
        HumanGesture.tapNodeOrBounds(service, quickBtn)
        delay(600)
        val scanBtn = core.findFirstByTexts(service.rootInActiveWindow ?: root, listOf("扫一扫"))
            ?: return false to "未找到“扫一扫”"
        HumanGesture.tapNodeOrBounds(service, scanBtn)
        delay(1000)

        val scanRoot = service.rootInActiveWindow ?: return false to "未进入扫一扫界面"
        val albumBtn = core.findFirstByTexts(scanRoot, listOf("相册", "从相册选取"))
            ?: core.findFirstByContentDesc(scanRoot, listOf("相册"))
            ?: return false to "未找到扫一扫相册按钮"
        HumanGesture.tapNodeOrBounds(service, albumBtn)
        delay(900)

        val picker = service.rootInActiveWindow ?: return false to "未打开相册"
        val firstImg = core.findNodesByClass(picker, listOf("android.widget.ImageView")).firstOrNull { n ->
            val r = android.graphics.Rect()
            n.getBoundsInScreen(r)
            r.top > 180 && r.width() > 100 && r.height() > 100
        } ?: return false to "未找到刚保存的二维码图片"
        HumanGesture.tapNodeOrBounds(service, firstImg)
        delay(1500)

        val joinRoot = service.rootInActiveWindow
        val joinBtn = joinRoot?.let { core.findFirstByTexts(it, listOf("加入群聊", "加入该群聊", "进入群聊")) }
        if (joinBtn != null) {
            HumanGesture.tapNodeOrBounds(service, joinBtn)
            delay(1000)
        }
        core.navigateBackToHome(rule)
        return true to gson.toJson(mapOf("joinedViaQr" to saved.fileName))
    }

    /**
     * WorkTool type=245: modify my nickname in an external group.
     */
    private suspend fun modifyMyGroupNickname(item: RawCommandItem): Pair<Boolean, String> {
        val target = item.groupName.ifBlank { item.titleList.firstOrNull().orEmpty() }.trim()
        val nickname = (item.friend?.name ?: item.objectName.ifBlank { item.receivedContent }).trim()
        if (target.isEmpty() || nickname.isEmpty()) return false to "groupName 或新昵称为空"
        val rule = ruleProvider()
        core.ensureWeComForeground(rule)
        if (!openGroupSettings(target, rule)) return false to "未能进入群设置页: $target"

        val ok = editSimpleTextSetting("我在本群的昵称", nickname)
        core.navigateBackToHome(rule)
        return if (ok) true to gson.toJson(mapOf("groupName" to target, "myNickname" to nickname))
        else false to "未找到“我在本群的昵称”设置项"
    }

    /**
     * WorkTool type=213: add or update friend by phone/name (deprecated markExtra omitted).
     */
    private suspend fun addOrUpdateFriend(item: RawCommandItem): Pair<Boolean, String> {
        val friend = item.friend ?: return false to "friend 对象为空"
        val query = friend.phone.ifBlank { friend.name }.trim()
        if (query.isEmpty()) return false to "friend.phone 与 friend.name 均为空"
        val rule = ruleProvider()
        core.ensureWeComForeground(rule)
        core.navigateBackToHome(rule)

        val root = service.rootInActiveWindow ?: return false to "无法获取企微首页"
        val quickBtn = core.findFirstByIds(root, listOf("com.tencent.wework:id/o8e"))
            ?: return false to "未找到右上角快捷操作按钮"
        HumanGesture.tapNodeOrBounds(service, quickBtn)
        delay(600)
        val addEntry = core.findFirstByTexts(service.rootInActiveWindow ?: root, listOf("添加客户", "添加朋友", "添加联系人"))
            ?: return false to "未找到“添加客户”入口"
        HumanGesture.tapNodeOrBounds(service, addEntry)
        delay(800)

        val addRoot = service.rootInActiveWindow ?: return false to "未进入添加客户页"
        val searchEntry = core.findFirstByTexts(addRoot, listOf("搜索手机号添加", "手机号", "搜索"))
            ?: core.findFirstByClass(addRoot, "android.widget.EditText")
            ?: return false to "未找到手机号搜索框"
        HumanGesture.tapNodeOrBounds(service, searchEntry)
        delay(500)
        val edit = core.findFirstByClass(service.rootInActiveWindow ?: addRoot, "android.widget.EditText")
            ?: return false to "未找到输入框"
        core.inputTextWithFallback(edit, query)
        delay(900)

        val searchRes = service.rootInActiveWindow ?: return false to "搜索结果为空"
        val hit = findTextContains(searchRes, listOf("查找", query))
            ?: return false to "未找到匹配联系人: $query"
        HumanGesture.tapNodeOrBounds(service, hit)
        delay(1000)

        val profileRoot = service.rootInActiveWindow ?: return false to "未打开联系人资料页"
        val addBtn = core.findFirstByTexts(profileRoot, listOf("添加为联系人", "加为好友", "添加"))
        if (addBtn != null) {
            HumanGesture.tapNodeOrBounds(service, addBtn)
            delay(700)
            if (friend.leavingMsg.isNotBlank()) {
                service.rootInActiveWindow?.let { r ->
                    core.findFirstByClass(r, "android.widget.EditText")?.let {
                        core.inputTextWithFallback(it, friend.leavingMsg)
                        delay(300)
                    }
                }
            }
            service.rootInActiveWindow?.let { r ->
                core.findFirstByTexts(r, listOf("发送添加邀请", "发送", "确定"))?.let {
                    HumanGesture.tapNodeOrBounds(service, it)
                    delay(600)
                }
            }
        }
        if (friend.markName.isNotBlank()) {
            editSimpleTextSetting("设置备注和描述", friend.markName)
        }
        core.navigateBackToHome(rule)
        return true to gson.toJson(mapOf("friend" to query, "markName" to friend.markName))
    }

    /**
     * WorkTool type=220: add friend from external group member list.
     */
    private suspend fun addFriendFromGroup(item: RawCommandItem): Pair<Boolean, String> {
        val target = item.groupName.trim()
        val memberName = (item.friend?.name ?: item.objectName).trim()
        if (target.isEmpty() || memberName.isEmpty()) return false to "groupName 或目标成员名为空"
        val rule = ruleProvider()
        core.ensureWeComForeground(rule)
        if (!openGroupSettings(target, rule)) return false to "未能进入群设置页: $target"

        val memberNode = scrollAndFindText(listOf(memberName), maxScrolls = 3)
            ?: return false to "未在群成员中找到: $memberName"
        HumanGesture.tapNodeOrBounds(service, memberNode)
        delay(800)
        val profile = service.rootInActiveWindow ?: return false to "未打开成员资料页"
        val addBtn = core.findFirstByTexts(profile, listOf("添加为联系人", "加为好友"))
            ?: return false to "该成员已是好友或不支持直接添加"
        HumanGesture.tapNodeOrBounds(service, addBtn)
        delay(600)
        service.rootInActiveWindow?.let { r ->
            core.findFirstByTexts(r, listOf("发送添加邀请", "发送", "确定"))?.let {
                HumanGesture.tapNodeOrBounds(service, it)
                delay(500)
            }
        }
        core.navigateBackToHome(rule)
        return true to gson.toJson(mapOf("groupName" to target, "addedMember" to memberName))
    }

    /**
     * WorkTool type=225: modify group member remark name.
     */
    private suspend fun modifyGroupMemberRemark(item: RawCommandItem): Pair<Boolean, String> {
        val target = item.groupName.trim()
        val memberName = (item.friend?.name ?: item.objectName).trim()
        val markName = (item.friend?.markName ?: item.receivedContent).trim()
        if (target.isEmpty() || memberName.isEmpty() || markName.isEmpty()) {
            return false to "groupName、成员名或新备注为空"
        }
        val rule = ruleProvider()
        core.ensureWeComForeground(rule)
        if (!openGroupSettings(target, rule)) return false to "未能进入群设置页: $target"

        val memberNode = scrollAndFindText(listOf(memberName), maxScrolls = 3)
            ?: return false to "未在群成员中找到: $memberName"
        HumanGesture.tapNodeOrBounds(service, memberNode)
        delay(800)
        val ok = editSimpleTextSetting("设置备注和描述", markName)
        core.navigateBackToHome(rule)
        return if (ok) true to gson.toJson(mapOf("member" to memberName, "markName" to markName))
        else false to "未找到“设置备注和描述”入口"
    }

    /**
     * WorkTool type=234 & type=236: delete contact (optionally checking one-way status for 236).
     */
    private suspend fun deleteContact(item: RawCommandItem, onlyOneWay: Boolean): Pair<Boolean, String> {
        val target = (item.friend?.name ?: item.friend?.phone ?: item.objectName).trim()
        if (target.isEmpty()) return false to "待删除联系人名称为空"
        val rule = ruleProvider()
        core.ensureWeComForeground(rule)
        if (!core.openRoomDirectOrSearch(target, rule)) return false to "未找到联系人: $target"
        delay(rule.polling.postClickDelayMs)
        if (onlyOneWay) {
            val chatTexts = service.rootInActiveWindow?.let { core.collectTexts(it) }.orEmpty()
            val isOneWay = chatTexts.any { it.contains("开启了朋友验证") || it.contains("不是对方好友") || it.contains("已被对方删除") }
            if (!isOneWay) {
                core.navigateBackToHome(rule)
                return false to "未检测到单向好友删除提示，已跳过保护: $target"
            }
        }
        val chatRoot = service.rootInActiveWindow ?: return false to "无法获取会话窗口"
        val moreBtn = core.findFirstByIds(chatRoot, listOf("com.tencent.wework:id/o8e"))
            ?: return false to "未找到右上角更多按钮"
        HumanGesture.tapNodeOrBounds(service, moreBtn)
        delay(800)
        val delBtn = scrollAndFindText(listOf("删除联系人", "删除"), maxScrolls = 3)
            ?: return false to "未找到删除联系人按钮"
        HumanGesture.tapNodeOrBounds(service, delBtn)
        delay(500)
        service.rootInActiveWindow?.let { r ->
            core.findFirstByTexts(r, listOf("删除", "确定"))?.let { HumanGesture.tapNodeOrBounds(service, it) }
        }
        delay(600)
        core.navigateBackToHome(rule)
        return true to gson.toJson(mapOf("deletedContact" to target, "onlyOneWay" to onlyOneWay))
    }

    /**
     * WorkTool type=235: click chat recommendation bar inside a room.
     */
    private suspend fun clickChatRecommendation(item: RawCommandItem): Pair<Boolean, String> {
        val target = item.titleList.firstOrNull()?.ifBlank { item.groupName } ?: item.groupName
        val kw = item.objectName.ifBlank { item.receivedContent }.trim()
        if (target.isBlank() || kw.isBlank()) return false to "目标会话或推荐条关键词为空"
        val rule = ruleProvider()
        core.ensureWeComForeground(rule)
        if (!core.openRoomDirectOrSearch(target, rule)) return false to "未能打开会话: $target"
        delay(rule.polling.postClickDelayMs)
        val root = service.rootInActiveWindow ?: return false to "无法获取聊天窗口"
        val hit = findTextContains(root, listOf(kw)) ?: return false to "未找到推荐条: $kw"
        HumanGesture.tapNodeOrBounds(service, hit)
        delay(500)
        core.navigateBackToHome(rule)
        return true to gson.toJson(mapOf("clickedRecommendation" to kw))
    }

    /**
     * WorkTool type=237: clean WeCom local storage cache via drawer (o97) -> 设置 -> 通用 -> 存储空间 -> 清理缓存.
     */
    private suspend fun cleanStorage(): Pair<Boolean, String> {
        val rule = ruleProvider()
        core.ensureWeComForeground(rule)
        core.navigateBackToHome(rule)
        val root = service.rootInActiveWindow ?: return false to "无法获取企微首页"
        val menuBtn = core.findFirstByIds(root, listOf("com.tencent.wework:id/o97"))
            ?: core.findFirstByContentDesc(root, listOf("菜单"))
            ?: return false to "未找到左上角菜单按钮"
        HumanGesture.tapNodeOrBounds(service, menuBtn)
        delay(700)
        val setBtn = core.findFirstByTexts(service.rootInActiveWindow ?: root, listOf("设置"))
            ?: return false to "侧边栏未找到“设置”"
        HumanGesture.tapNodeOrBounds(service, setBtn)
        delay(700)
        val genBtn = scrollAndFindText(listOf("通用"), maxScrolls = 2)
            ?: return false to "设置页未找到“通用”"
        HumanGesture.tapNodeOrBounds(service, genBtn)
        delay(700)
        val storageBtn = scrollAndFindText(listOf("存储空间", "空间管理", "清理缓存", "聊天记录和文件", "存储"), maxScrolls = 4)
            ?: return false to "通用页未找到“存储空间/空间管理”"
        HumanGesture.tapNodeOrBounds(service, storageBtn)
        delay(1200)
        val cleanBtn = scrollAndFindText(listOf("清理缓存", "清理", "前往清理"), maxScrolls = 2)
        if (cleanBtn != null) {
            HumanGesture.tapNodeOrBounds(service, cleanBtn)
            delay(800)
            service.rootInActiveWindow?.let { r ->
                core.findFirstByTexts(r, listOf("确定", "清理"))?.let { HumanGesture.tapNodeOrBounds(service, it) }
            }
            delay(800)
        }
        core.navigateBackToHome(rule)
        return true to """{"cleaned":true}"""
    }

    private suspend fun tapChatPlusButton(chatRoot: AccessibilityNodeInfo, rule: RuleConfig): Boolean {
        val inputNode = core.findFirstByClass(chatRoot, rule.selectors.chatInputClass) ?: return false
        val inputRect = android.graphics.Rect()
        inputNode.getBoundsInScreen(inputRect)
        if (inputRect.height() <= 0) return false
        val dm = service.resources.displayMetrics
        // The '+' button in WeCom 5.0.x is always the rightmost icon aligned horizontally with the chat EditText (iv1).
        val plusX = dm.widthPixels - (dm.widthPixels * 0.068f)
        return HumanGesture.tapPoint(service, plusX, inputRect.exactCenterY())
    }

    private suspend fun openGroupSettings(target: String, rule: RuleConfig): Boolean {
        if (!core.openRoomDirectOrSearch(target, rule)) return false
        delay(rule.polling.postClickDelayMs)
        val chatRoot = service.rootInActiveWindow ?: return false
        val moreBtn = core.findFirstByIds(chatRoot, listOf("com.tencent.wework:id/o8e"))
            ?: core.findFirstByContentDesc(chatRoot, listOf("更多", "聊天信息", "群聊信息"))
            ?: return false
        HumanGesture.tapNodeOrBounds(service, moreBtn)
        delay(800)
        return true
    }

    private suspend fun editSimpleTextSetting(
        entryLabel: String,
        newValue: String,
        saveTexts: List<String> = listOf("保存", "确定", "完成")
    ): Boolean {
        val entry = scrollAndFindText(listOf(entryLabel), maxScrolls = 3) ?: return false
        HumanGesture.tapNodeOrBounds(service, entry)
        delay(700)
        val editRoot = service.rootInActiveWindow ?: return false
        val edit = core.findFirstByClass(editRoot, "android.widget.EditText") ?: return false
        if (!core.inputTextWithFallback(edit, newValue)) return false
        delay(400)
        val saveBtn = core.findFirstByTexts(service.rootInActiveWindow ?: editRoot, saveTexts) ?: return false
        HumanGesture.tapNodeOrBounds(service, saveBtn)
        delay(600)
        // Some dialogs (like 群公告 发布) show a secondary confirmation button
        service.rootInActiveWindow?.let { r ->
            core.findFirstByTexts(r, listOf("发布", "确定"))?.let {
                HumanGesture.tapNodeOrBounds(service, it)
                delay(500)
            }
        }
        return true
    }

    private suspend fun scrollAndFindText(labels: List<String>, maxScrolls: Int = 3): AccessibilityNodeInfo? {
        repeat(maxScrolls + 1) { attempt ->
            val root = service.rootInActiveWindow ?: return null
            val exact = core.findFirstByTexts(root, labels) ?: findTextContains(root, labels)
            if (exact != null) return exact
            if (attempt < maxScrolls) {
                HumanGesture.scrollDown(service)
                delay(500)
            }
        }
        return null
    }

    private fun findTextContains(root: AccessibilityNodeInfo, keywords: List<String>): AccessibilityNodeInfo? {
        for (kw in keywords) {
            val list = root.findAccessibilityNodeInfosByText(kw)
            val hit = list?.firstOrNull {
                val t = it.text?.toString()?.trim().orEmpty()
                t.contains(kw) && it.className?.toString() != "android.widget.EditText"
            }
            if (hit != null) return hit
        }
        return null
    }
}
