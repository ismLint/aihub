package com.ismlint.aihub.data.settings;

import android.content.Context;
import android.content.SharedPreferences;

import androidx.annotation.NonNull;

public final class LocalSettingsRepository implements SettingsRepository {
    private static final String PREFS = "aihub_settings";
    private final SharedPreferences preferences;

    public LocalSettingsRepository(@NonNull Context context) {
        preferences = context.getApplicationContext().getSharedPreferences(PREFS, Context.MODE_PRIVATE);
    }

    @NonNull @Override public String getTheme() { return preferences.getString("theme", "System default"); }
    @Override public void setTheme(@NonNull String theme) { preferences.edit().putString("theme", theme).apply(); }
    @NonNull @Override public String getLanguage() { return preferences.getString("language", "English"); }
    @Override public void setLanguage(@NonNull String language) { preferences.edit().putString("language", language).apply(); }
    @Override public boolean isSendOnEnter() { return preferences.getBoolean("send_on_enter", true); }
    @Override public void setSendOnEnter(boolean enabled) { preferences.edit().putBoolean("send_on_enter", enabled).apply(); }
    @Override public boolean isShowHistory() { return preferences.getBoolean("show_history", true); }
    @Override public void setShowHistory(boolean enabled) { preferences.edit().putBoolean("show_history", enabled).apply(); }
    @Override public boolean isNotificationsEnabled() { return preferences.getBoolean("notifications", true); }
    @Override public void setNotificationsEnabled(boolean enabled) { preferences.edit().putBoolean("notifications", enabled).apply(); }
}
