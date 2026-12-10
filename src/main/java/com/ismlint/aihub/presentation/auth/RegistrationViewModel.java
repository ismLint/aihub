package com.ismlint.aihub.presentation.auth;

import androidx.lifecycle.ViewModel;

import com.ismlint.aihub.presentation.auth.validation.AuthFormValidator;

public final class RegistrationViewModel extends ViewModel {
    private final AuthFormValidator validator = new AuthFormValidator();

    public AuthFormValidator.RegistrationResult validate(String email, String username, String password,
                                                          String repeatedPassword, boolean termsAccepted) {
        return validator.validateRegistration(email, username, password, repeatedPassword, termsAccepted);
    }
}
