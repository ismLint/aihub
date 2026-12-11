package com.ismlint.aihub.presentation.profile;

import androidx.annotation.NonNull;
import androidx.lifecycle.ViewModel;

import com.ismlint.aihub.data.session.SessionRepository;

public final class ProfileViewModel extends ViewModel {
    private final SessionRepository repository;

    public ProfileViewModel(@NonNull SessionRepository repository) { this.repository = repository; }
    @NonNull public String getUsername() { return repository.getUsername(); }
    @NonNull public String getEmail() { return repository.getEmail(); }
    public void logout() { repository.clearSession(); }
}
