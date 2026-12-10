package com.ismlint.aihub.di;

import com.ismlint.aihub.BuildConfig;
import com.ismlint.aihub.core.network.ApiClient;
import com.ismlint.aihub.core.network.ApiErrorParser;
import com.ismlint.aihub.data.chat.ChatRepository;
import com.ismlint.aihub.data.chat.LocalChatRepository;
import com.google.gson.Gson;

import java.util.Collections;

/** App-scoped dependency composition root. */
public final class AppContainer {
    public final ApiClient apiClient;
    public final ApiErrorParser apiErrorParser;
    public final ChatRepository chatRepository;

    public AppContainer() {
        Gson gson = new Gson();
        apiClient = new ApiClient(BuildConfig.API_BASE_URL, Collections.emptyList());
        apiErrorParser = new ApiErrorParser(gson);
        chatRepository = new LocalChatRepository();
    }
}
