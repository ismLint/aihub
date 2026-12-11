package com.ismlint.aihub.data.session;

import androidx.annotation.NonNull;

public interface SessionRepository {
    void markLoggedIn();
    void clearSession();
    boolean isLoggedIn();
    @NonNull String getUsername();
    @NonNull String getEmail();
}
