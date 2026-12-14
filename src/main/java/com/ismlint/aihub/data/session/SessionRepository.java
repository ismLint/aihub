package com.ismlint.aihub.data.session;

import androidx.annotation.NonNull;

public interface SessionRepository {
    void markLoggedIn(@NonNull String username, @NonNull String email);
    void clearSession();
    boolean isLoggedIn();
    @NonNull String getUsername();
    @NonNull String getEmail();
}
