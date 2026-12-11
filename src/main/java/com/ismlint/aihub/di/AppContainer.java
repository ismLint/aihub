package com.ismlint.aihub.di;

import com.ismlint.aihub.BuildConfig;
import com.ismlint.aihub.core.network.ApiClient;
import com.ismlint.aihub.core.network.ApiErrorParser;
import com.ismlint.aihub.data.chat.ChatRepository;
import com.ismlint.aihub.data.chat.LocalChatRepository;
import com.ismlint.aihub.data.auth.DemoUserRepository;
import com.ismlint.aihub.data.provider.LocalProviderRepository;
import com.ismlint.aihub.data.provider.ProviderRepository;
import com.ismlint.aihub.data.session.LocalSessionRepository;
import com.ismlint.aihub.data.session.SessionRepository;
import com.ismlint.aihub.data.settings.LocalSettingsRepository;
import com.ismlint.aihub.data.settings.SettingsRepository;
import com.google.gson.Gson;
import android.content.Context;

import java.util.Collections;

/** App-scoped dependency composition root. */
public final class AppContainer {
    public final ApiClient apiClient;
    public final ApiErrorParser apiErrorParser;
    public final ChatRepository chatRepository;
    public final DemoUserRepository demoUserRepository;
    public final SessionRepository sessionRepository;
    public final SettingsRepository settingsRepository;
    public final ProviderRepository providerRepository;

    public AppContainer(Context applicationContext) {
        Gson gson = new Gson();
        apiClient = new ApiClient(BuildConfig.API_BASE_URL, Collections.emptyList());
        apiErrorParser = new ApiErrorParser(gson);
        chatRepository = new LocalChatRepository();
        demoUserRepository = new DemoUserRepository();
        sessionRepository = new LocalSessionRepository(applicationContext);
        settingsRepository = new LocalSettingsRepository(applicationContext);
        providerRepository = new LocalProviderRepository();
    }
}
