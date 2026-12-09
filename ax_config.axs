var W = {};
var STATE = {
    messages: [],
    thinking: false,
    model:    "",
    has_key:  false,
};

function InitService() {
    _createDock();
    ax.plugin_service_command("LLM-Bridge", "status", {});
}

function RegisterServiceCommands() { /* no CLI commands */ }

function _createDock() {
    W.headerLabel = form.create_label("LLM Bridge -- Adaptix AI Assistant");
    W.modelLabel  = form.create_label("Model: loading...");
    W.statusDot   = form.create_label("Status: ...");

    var headerGrid = form.create_gridlayout();
    headerGrid.addWidget(W.headerLabel, 0, 0, 1, 2);
    headerGrid.addWidget(W.modelLabel,  1, 0, 1, 1);
    headerGrid.addWidget(W.statusDot,   1, 1, 1, 1);

    var headerPanel = form.create_panel();
    headerPanel.setLayout(headerGrid);

    W.chatArea = form.create_textmulti("");
    W.chatArea.setReadOnly(true);
    W.chatArea.setPlaceholder("Type a message to chat with the AI...");

    W.inputField = form.create_textmulti("");
    W.inputField.setPlaceholder("Type your message here...");
    W.inputField.setMaximumHeight(60);

    var sendBtn  = form.create_button("Send");
    var clearBtn = form.create_button("Clear Chat");

    form.connect(sendBtn, "clicked", function() {
        _sendMessage();
    });

    form.connect(clearBtn, "clicked", function() {
        _clearChat();
    });

    var btnLayout = form.create_hlayout();
    btnLayout.addWidget(sendBtn);
    btnLayout.addWidget(form.create_hspacer());
    btnLayout.addWidget(clearBtn);

    var btnPanel = form.create_panel();
    btnPanel.setLayout(btnLayout);

    var mainLayout = form.create_vlayout();
    mainLayout.addWidget(headerPanel);
    mainLayout.addWidget(W.chatArea);
    mainLayout.addWidget(W.inputField);
    mainLayout.addWidget(btnPanel);

    var dock = form.create_ext_dialog("LLM Bridge");
    dock.setSize(800, 600);
    dock.setLayout(mainLayout);
    dock.setButtonsText("", "");

    W.dock = dock;
}

function _sendMessage() {
    if (STATE.thinking) return;

    var text = W.inputField.text();
    if (!text || text.trim() === "") return;

    text = text.trim();

    if (!STATE.has_key) {
        _appendChat("SYSTEM", "API key not configured. Edit config.yaml and add your api_key.", "system");
        return;
    }

    _appendChat("You", text, "user");

    W.inputField.setText("");

    STATE.thinking = true;
    _updateStatus("thinking");

    ax.plugin_service_command("LLM-Bridge", "chat", {"message": text});
}

function _clearChat() {
    STATE.messages = [];
    W.chatArea.setText("");
    ax.plugin_service_command("LLM-Bridge", "clear", {});
    _appendChat("SYSTEM", "Chat cleared. Conversation history deleted.", "system");
}

function _appendChat(sender, text, type) {
    var ts  = _fmtNow();
    var prefix = "";

    if (type === "user") {
        prefix = "[" + ts + "] [You]:\n";
    } else if (type === "assistant") {
        prefix = "[" + ts + "] [AI]:\n";
    } else if (type === "tool") {
        prefix = "[" + ts + "] [TOOL] ";
    } else {
        prefix = "[" + ts + "] [SYS] ";
    }

    var line = prefix + text + "\n\n";

    STATE.messages.unshift(line);

    if (STATE.messages.length > 500) {
        STATE.messages = STATE.messages.slice(0, 500);
    }

    if (W.chatArea) {
        W.chatArea.setText(STATE.messages.join("----------------------------------------\n"));
    }
}

function _updateStatus(status) {
    if (!W.statusDot) return;

    if (status === "ready") {
        W.statusDot.setText("Status: Ready");
    } else if (status === "thinking") {
        W.statusDot.setText("Status: Thinking...");
    } else if (status === "error") {
        W.statusDot.setText("Status: Error");
    } else {
        W.statusDot.setText("Status: " + status);
    }
}

function data_handler(data) {
    var msg;
    try { msg = JSON.parse(data); } catch(e) { return; }

    var action = msg.action;

    if (action === "status") {
        STATE.model   = msg.model   || STATE.model;
        STATE.has_key = msg.has_key || false;
        var fmt = msg.api_format || "claude";

        if (W.modelLabel) {
            W.modelLabel.setText("Model: " + STATE.model + " (" + fmt + ")");
        }

        if (STATE.has_key) {
            _updateStatus("ready");
        } else {
            _updateStatus("No API Key");
            _appendChat("SYSTEM", "API key not configured. Edit config.yaml and restart.", "system");
        }

    } else if (action === "thinking") {
        STATE.thinking = true;
        _updateStatus("thinking");

    } else if (action === "chat_response") {
        STATE.thinking = false;
        _updateStatus("ready");
        _appendChat("AI", msg.message || "", "assistant");

    } else if (action === "tool_status") {
        var toolName = msg.tool_name || "?";
        var status   = msg.status    || "?";

        // Only update the status indicator, no chat logs
        if (status === "executing") {
            _updateStatus("Tool: " + toolName);
        } else if (status === "completed") {
            _updateStatus("thinking");
        }

    } else if (action === "cleared") {
        // Already handled locally

    } else if (action === "error") {
        STATE.thinking = false;
        _updateStatus("error");
        _appendChat("ERROR", msg.message || "Unknown error", "system");
    }
}

function _fmtNow() {
    var d   = new Date();
    var pad = function(n) { return n < 10 ? "0" + n : String(n); };
    return pad(d.getHours()) + ":" +
           pad(d.getMinutes()) + ":" +
           pad(d.getSeconds());
}
