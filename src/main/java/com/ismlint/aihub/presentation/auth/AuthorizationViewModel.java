package com.ismlint.aihub.presentation.auth;

import androidx.lifecycle.ViewModel;

import com.ismlint.aihub.presentation.auth.validation.AuthFormValidator;
import com.ismlint.aihub.data.auth.DemoUserRepository;

public final class AuthorizationViewModel extends ViewModel {
    private final AuthFormValidator validator = new AuthFormValidator();
    private final DemoUserRepository userRepository;

    public AuthorizationViewModel() { this(new DemoUserRepository()); }

    public AuthorizationViewModel(DemoUserRepository userRepository) { this.userRepository = userRepository; }

    public AuthFormValidator.LoginResult validate(String usernameOrEmail, String password) {
        AuthFormValidator.LoginResult result = validator.validateLogin(usernameOrEmail, password);
        if (result.isValid() && !userRepository.authenticate(usernameOrEmail, password)) {
            return AuthFormValidator.LoginResult.invalidCredentials();
        }
        return result;
    }
}
