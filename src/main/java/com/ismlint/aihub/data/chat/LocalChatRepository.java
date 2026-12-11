package com.ismlint.aihub.data.chat;

import androidx.annotation.NonNull;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

/** Local Phase 2.2 data source. It intentionally performs no network request. */
public final class LocalChatRepository implements ChatRepository {
    private final List<ChatMessage> messages = new ArrayList<>();
    @NonNull
    @Override public String getMockReply(@NonNull String prompt, @NonNull String modelName) {
        return "Hello! I'm a demo response from " + modelName + ".\n"
                + "Your message was received locally. How else can I help?";
    }
    @Override public synchronized void addMessages(@NonNull ChatMessage userMessage, @NonNull ChatMessage assistantMessage) {
        messages.add(userMessage);
        messages.add(assistantMessage);
    }

    @Override public synchronized void clearMessages() { messages.clear(); }

    @NonNull @Override public synchronized List<ChatMessage> getMessages() {
        return Collections.unmodifiableList(new ArrayList<>(messages));
    }
}
