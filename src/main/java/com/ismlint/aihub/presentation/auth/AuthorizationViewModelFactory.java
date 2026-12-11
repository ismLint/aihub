package com.ismlint.aihub.presentation.auth;

import androidx.annotation.NonNull;
import androidx.lifecycle.ViewModel;
import androidx.lifecycle.ViewModelProvider;

import com.ismlint.aihub.data.auth.DemoUserRepository;

public final class AuthorizationViewModelFactory implements ViewModelProvider.Factory {
    private final DemoUserRepository repository;

    public AuthorizationViewModelFactory(@NonNull DemoUserRepository repository) { this.repository = repository; }

    @NonNull
    @Override
    @SuppressWarnings("unchecked")
    public <T extends ViewModel> T create(@NonNull Class<T> modelClass) {
        if (modelClass.isAssignableFrom(AuthorizationViewModel.class)) return (T) new AuthorizationViewModel(repository);
        throw new IllegalArgumentException("Unknown ViewModel: " + modelClass);
    }
}
