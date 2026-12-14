package com.ismlint.aihub.data.auth;

import androidx.annotation.NonNull;

/** Temporary local-only test account. Remove when real authentication is introduced. */
public final class DemoUserRepository {
    public static final String TEST_USERNAME = "test";
    public static final String TEST_EMAIL = "test@aihub.demo";
    public static final String TEST_PASSWORD = "123123";

    public boolean authenticate(@NonNull String usernameOrEmail, @NonNull String password) {
        String identity = usernameOrEmail.trim();
        return (TEST_USERNAME.equals(identity) || TEST_EMAIL.equalsIgnoreCase(identity))
                && TEST_PASSWORD.equals(password);
    }

    @NonNull public String getUsername() { return TEST_USERNAME; }

    @NonNull public String getEmail() { return TEST_EMAIL; }
}
