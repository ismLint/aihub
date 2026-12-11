package com.ismlint.aihub.data.auth;

import androidx.annotation.NonNull;

/** Temporary local-only test account. Remove when real authentication is introduced. */
public final class DemoUserRepository {
    public static final String TEST_USERNAME = "test";
    public static final String TEST_PASSWORD = "123123";

    public boolean authenticate(@NonNull String usernameOrEmail, @NonNull String password) {
        return TEST_USERNAME.equals(usernameOrEmail.trim()) && TEST_PASSWORD.equals(password);
    }
}
