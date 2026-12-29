// The permission mode of one of Alma's own chats (server-go
// internal/toolapproval/mode.go): what its tools do before they run. The
// desktop keeps the same three in More (composer_perm.go); an agent's chat
// has its own (AgentPaneView.permissionItems).

import SwiftUI

enum ToolMode: String, CaseIterable, Identifiable, Sendable {
    case ask, auto, bypass

    var id: String { rawValue }
    var label: String {
        switch self {
        case .ask: String(localized: "Ask every time")
        case .auto: String(localized: "Auto mode")
        case .bypass: String(localized: "Full access")
        }
    }
    var detail: String {
        switch self {
        case .ask: String(localized: "Tools ask before they run")
        case .auto: String(localized: "Only dangerous commands ask")
        case .bypass: String(localized: "Nothing asks in this chat")
        }
    }
    var symbol: String { PermissionMark.symbol(for: rawValue) }
}

@MainActor @Observable
final class ToolModes {
    struct Chat: Equatable, Sendable {
        var mode: ToolMode
        /// Whether a tool here would ask at all: not with "Auto-approve all
        /// tool requests" on, in a trusted project or a routine's chat.
        var asks: Bool
    }

    /// By chat, `newChat` for one with no row yet. None: not asked about yet,
    /// or a server older than the modes.
    private(set) var chats: [String: Chat] = [:]
    /// Goes up with each connection: what is on screen asks again.
    private(set) var connects = 0
    static let newChat = ""

    /// Changes heard or made, by chat: an answer asked for before one is old.
    @ObservationIgnored private var changes: [String: Int] = [:]
    @ObservationIgnored private var sending: [String: Int] = [:]
    /// Another computer's chats after each `clear`.
    @ObservationIgnored private var epoch = 0

    func connected() { connects &+= 1 }

    func clear() {
        epoch &+= 1
        chats = [:]
        sending = [:]
    }

    /// A new chat got its row: shown as before until it is asked about.
    func created(_ id: String) {
        if chats[id] == nil, let new = chats[Self.newChat] { chats[id] = Chat(mode: .ask, asks: new.asks) }
    }

    /// A chat's mode changed on the server: here, on the desktop, or by
    /// "Allow in This Chat".
    func heard(_ id: String, _ mode: ToolMode) {
        changes[id, default: 0] &+= 1
        if sending[id] == nil { put(id) { $0.mode = mode } }
    }

    private func put(_ id: String, _ change: (inout Chat) -> Void) {
        guard var c = chats[id] else { return }
        change(&c)
        if chats[id] != c { chats[id] = c }
    }

    func refresh(_ id: String, api: AlmaAPI) async {
        let at = epoch
        for _ in 0..<3 {
            let seen = changes[id, default: 0]
            guard let answer = try? await api.toolMode(of: id), at == epoch else { return }
            // Set or heard meanwhile: the answer may be from before it.
            if changes[id, default: 0] != seen || sending[id] != nil { continue }
            if chats[id] != answer.chat { chats[id] = answer.chat }
            return
        }
    }

    /// Shown at once, and put back when the server didn't take it.
    func set(_ id: String, _ mode: ToolMode, api: AlmaAPI) async throws {
        let before = chats[id], at = epoch
        chats[id] = Chat(mode: mode, asks: before?.asks ?? true)
        changes[id, default: 0] &+= 1
        let turn = changes[id, default: 0]
        sending[id] = turn
        defer {
            changes[id, default: 0] &+= 1
            if at == epoch, sending[id] == turn { sending[id] = nil }
        }
        do {
            try await api.setToolMode(id, mode)
        } catch {
            if at == epoch, sending[id] == turn { chats[id] = before }
            throw error
        }
    }

    #if DEBUG
    func devSeed(_ id: String, _ chat: Chat?) { chats[id] = chat }
    #endif
}

extension AlmaAPI {
    struct ToolModeAnswer: Sendable { var chat: ToolModes.Chat? }

    /// The chat's mode; no `chat` from a server that has none. `newChat`
    /// asks for a chat not made yet.
    func toolMode(of threadId: String) async throws -> ToolModeAnswer {
        let path = "/api/handoff/tool-approvals/grants"
        let r = try check(await backend.get(threadId.isEmpty ? path : path + Self.query([("threadId", threadId)])))
        guard let modes = r.json?["modes"]?.object else { return ToolModeAnswer() }
        return ToolModeAnswer(chat: .init(mode: modes[threadId]?.string.flatMap(ToolMode.init) ?? .ask,
                                          asks: r.json?["asks"]?.bool ?? false))
    }

    func setToolMode(_ threadId: String, _ mode: ToolMode) async throws {
        _ = try check(await backend.put("/api/handoff/tool-approvals/grants",
                                        json: ["threadId": .string(threadId), "mode": .string(mode.rawValue)]))
    }
}

extension AppModel {
    func refreshToolMode(_ id: String) async {
        guard let api else { return }
        await toolModes.refresh(id, api: api)
    }
}

/// Asks for the shown chat's mode, and again when the link comes back.
struct ToolModeRefresh: ViewModifier {
    @AppEnvironment private var app
    /// nil: a chat with none to pick.
    let id: String?

    private struct Ask: Equatable { var id: String?; var online: Bool; var connects: Int }

    func body(content: Content) -> some View {
        content.task(id: Ask(id: id, online: app.status.isOnline, connects: app.toolModes.connects)) {
            guard let id, app.status.isOnline else { return }
            await app.refreshToolMode(id)
        }
    }
}

/// The composer's shield, there only while the chat doesn't ask every time:
/// what it may do shows without opening More, and a tap changes it.
struct ComposerPermissionButton: View {
    let mode: ToolMode
    let items: () -> [AttachMenuItem]
    @Binding var open: Bool
    @State private var pressed = false

    var body: some View {
        ToolFace { PermissionMark(mode: mode.rawValue, size: 14) }
            .opacity(pressed ? 0.7 : 1)
            .accessibilityHidden(true)
            .overlay {
                AttachMenuButton(label: String(localized: "Permission mode") + ", " + mode.label, identifier: "composerPermission",
                                 items: items, open: $open, pressed: $pressed)
            }
    }

    static func rows(_ mode: ToolMode, pick: @escaping (ToolMode) -> Void) -> [AttachMenuItem] {
        ToolMode.allCases.map { m in
            AttachMenuItem(title: m.label, image: m.symbol, subtitle: m.detail, checked: m == mode) { pick(m) }
        }
    }
}
