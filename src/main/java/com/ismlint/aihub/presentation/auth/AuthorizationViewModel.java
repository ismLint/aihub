package com.ismlint.aihub.presentation.auth;

import androidx.lifecycle.ViewModel;

import com.ismlint.aihub.presentation.auth.validation.AuthFormValidator;

public final class AuthorizationViewModel extends ViewModel {
    private final AuthFormValidator validator = new AuthFormValidator();

    public AuthFormValidator.LoginResult validate(String usernameOrEmail, String password) {
        return validator.validateLogin(usernameOrEmail, password);
    }
}
