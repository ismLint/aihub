package com.ismlint.aihub.data.chat;

import androidx.annotation.NonNull;

/** Local Phase 2.2 data source. It intentionally performs no network request. */
public final class LocalChatRepository implements ChatRepository {
    @NonNull
    @Override public String getMockReply(@NonNull String prompt, @NonNull String modelName) {
        return "Hello! I'm a demo response from " + modelName + ".\n"
                + "Your message was received locally. How else can I help?";
    }
}
