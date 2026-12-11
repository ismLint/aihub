package com.ismlint.aihub.data.settings;

import androidx.annotation.NonNull;

public interface SettingsRepository {
    @NonNull String getTheme();
    void setTheme(@NonNull String theme);
    @NonNull String getLanguage();
    void setLanguage(@NonNull String language);
    boolean isSendOnEnter();
    void setSendOnEnter(boolean enabled);
    boolean isShowHistory();
    void setShowHistory(boolean enabled);
    boolean isNotificationsEnabled();
    void setNotificationsEnabled(boolean enabled);
}
