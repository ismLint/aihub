package com.ismlint.aihub.presentation.auth.validation;

import android.util.Patterns;

/** Local-only validation for the authentication forms. No credentials are persisted or sent. */
public final class AuthFormValidator {

    public LoginResult validateLogin(String usernameOrEmail, String password) {
        String identity = safeTrim(usernameOrEmail);
        String passwordValue = password == null ? "" : password;
        String identityError = null;
        String passwordError = null;

        if (identity.isEmpty()) {
            identityError = "Enter your username or email.";
        } else if (identity.contains("@") && !Patterns.EMAIL_ADDRESS.matcher(identity).matches()) {
            identityError = "Enter a valid email address.";
        }
        if (passwordValue.isEmpty()) {
            passwordError = "Enter your password.";
        }
        return new LoginResult(identityError, passwordError);
    }

    public RegistrationResult validateRegistration(String email, String username, String password,
                                                   String repeatedPassword, boolean termsAccepted) {
        String emailValue = safeTrim(email);
        String usernameValue = safeTrim(username);
        String passwordValue = password == null ? "" : password;
        String repeatedValue = repeatedPassword == null ? "" : repeatedPassword;

        String emailError = null;
        String usernameError = null;
        String passwordError = null;
        String repeatedPasswordError = null;
        String termsError = null;

        if (emailValue.isEmpty()) {
            emailError = "Enter your email.";
        } else if (!Patterns.EMAIL_ADDRESS.matcher(emailValue).matches()) {
            emailError = "Enter a valid email address.";
        }
        if (usernameValue.isEmpty()) {
            usernameError = "Enter a username.";
        }
        if (passwordValue.isEmpty()) {
            passwordError = "Enter a password.";
        }
        if (repeatedValue.isEmpty()) {
            repeatedPasswordError = "Repeat your password.";
        } else if (!passwordValue.equals(repeatedValue)) {
            repeatedPasswordError = "Passwords do not match.";
        }
        if (!termsAccepted) {
            termsError = "Please agree to the terms.";
        }
        return new RegistrationResult(emailError, usernameError, passwordError,
                repeatedPasswordError, termsError);
    }

    private static String safeTrim(String value) {
        return value == null ? "" : value.trim();
    }

    public static final class LoginResult {
        public final String identityError;
        public final String passwordError;

        private LoginResult(String identityError, String passwordError) {
            this.identityError = identityError;
            this.passwordError = passwordError;
        }

        public boolean isValid() {
            return identityError == null && passwordError == null;
        }

        public static LoginResult invalidCredentials() {
            return new LoginResult("Invalid demo username or password.", null);
        }
    }

    public static final class RegistrationResult {
        public final String emailError;
        public final String usernameError;
        public final String passwordError;
        public final String repeatedPasswordError;
        public final String termsError;

        private RegistrationResult(String emailError, String usernameError, String passwordError,
                                   String repeatedPasswordError, String termsError) {
            this.emailError = emailError;
            this.usernameError = usernameError;
            this.passwordError = passwordError;
            this.repeatedPasswordError = repeatedPasswordError;
            this.termsError = termsError;
        }

        public boolean isValid() {
            return emailError == null && usernameError == null && passwordError == null
                    && repeatedPasswordError == null && termsError == null;
        }
    }
}
