package com.ismlint.aihub.data.chat;

import androidx.annotation.NonNull;
import java.util.Collections;
import java.util.List;

public interface ChatRepository {
    @NonNull String getMockReply(@NonNull String prompt, @NonNull String modelName);
    default void addMessages(@NonNull ChatMessage userMessage, @NonNull ChatMessage assistantMessage) { }
    default void clearMessages() { }
    @NonNull default List<ChatMessage> getMessages() { return Collections.emptyList(); }
}
