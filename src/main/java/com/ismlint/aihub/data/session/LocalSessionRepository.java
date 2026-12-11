package com.ismlint.aihub.data.session;

import android.content.Context;
import android.content.SharedPreferences;

import androidx.annotation.NonNull;

public final class LocalSessionRepository implements SessionRepository {
    private static final String PREFS = "aihub_session";
    private static final String LOGGED_IN = "logged_in";
    private final SharedPreferences preferences;

    public LocalSessionRepository(@NonNull Context context) {
        preferences = context.getApplicationContext().getSharedPreferences(PREFS, Context.MODE_PRIVATE);
    }

    @Override public void markLoggedIn() { preferences.edit().putBoolean(LOGGED_IN, true).apply(); }
    @Override public void clearSession() { preferences.edit().clear().apply(); }
    @Override public boolean isLoggedIn() { return preferences.getBoolean(LOGGED_IN, false); }
    @NonNull @Override public String getUsername() { return "test"; }
    @NonNull @Override public String getEmail() { return "test@aihub.demo"; }
}
