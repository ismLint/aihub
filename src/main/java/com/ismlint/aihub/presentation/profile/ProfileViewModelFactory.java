package com.ismlint.aihub.presentation.profile;

import androidx.annotation.NonNull;
import androidx.lifecycle.ViewModel;
import androidx.lifecycle.ViewModelProvider;
import com.ismlint.aihub.data.session.SessionRepository;

public final class ProfileViewModelFactory implements ViewModelProvider.Factory {
    private final SessionRepository repository;
    public ProfileViewModelFactory(@NonNull SessionRepository repository) { this.repository = repository; }
    @NonNull @Override @SuppressWarnings("unchecked")
    public <T extends ViewModel> T create(@NonNull Class<T> modelClass) {
        if (modelClass.isAssignableFrom(ProfileViewModel.class)) return (T) new ProfileViewModel(repository);
        throw new IllegalArgumentException("Unknown ViewModel: " + modelClass);
    }
}
