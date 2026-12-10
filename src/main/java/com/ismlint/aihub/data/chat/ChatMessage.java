package com.ismlint.aihub.data.chat;

import androidx.annotation.NonNull;

public final class ChatMessage {
    private final String text;
    private final boolean fromUser;

    public ChatMessage(@NonNull String text, boolean fromUser) {
        this.text = text;
        this.fromUser = fromUser;
    }

    @NonNull public String getText() { return text; }
    public boolean isFromUser() { return fromUser; }
}
