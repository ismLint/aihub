package com.ismlint.aihub.data.session;

import android.content.Context;
import android.content.SharedPreferences;

import androidx.annotation.NonNull;

public final class LocalSessionRepository implements SessionRepository {
    private static final String PREFS = "aihub_session";
    private static final String LOGGED_IN = "logged_in";
    private static final String USERNAME = "username";
    private static final String EMAIL = "email";
    private final SharedPreferences preferences;

    public LocalSessionRepository(@NonNull Context context) {
        preferences = context.getApplicationContext().getSharedPreferences(PREFS, Context.MODE_PRIVATE);
    }

    @Override public void markLoggedIn(@NonNull String username, @NonNull String email) {
        preferences.edit().putBoolean(LOGGED_IN, true)
                .putString(USERNAME, username)
                .putString(EMAIL, email)
                .apply();
    }
    @Override public void clearSession() { preferences.edit().clear().apply(); }
    @Override public boolean isLoggedIn() { return preferences.getBoolean(LOGGED_IN, false); }
    @NonNull @Override public String getUsername() { return preferences.getString(USERNAME, "test"); }
    @NonNull @Override public String getEmail() { return preferences.getString(EMAIL, "test@aihub.demo"); }
}
