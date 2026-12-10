package com.ismlint.aihub.data.chat;

import androidx.annotation.NonNull;

public interface ChatRepository {
    @NonNull String getMockReply(@NonNull String prompt, @NonNull String modelName);
}
