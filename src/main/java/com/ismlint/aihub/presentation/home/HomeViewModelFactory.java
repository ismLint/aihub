package com.ismlint.aihub.presentation.home;

import androidx.annotation.NonNull;
import androidx.lifecycle.ViewModel;
import androidx.lifecycle.ViewModelProvider;

import com.ismlint.aihub.data.chat.ChatRepository;

public final class HomeViewModelFactory implements ViewModelProvider.Factory {
    private final ChatRepository repository;

    public HomeViewModelFactory(@NonNull ChatRepository repository) { this.repository = repository; }

    @NonNull
    @Override
    @SuppressWarnings("unchecked")
    public <T extends ViewModel> T create(@NonNull Class<T> modelClass) {
        if (modelClass.isAssignableFrom(HomeViewModel.class)) return (T) new HomeViewModel(repository);
        throw new IllegalArgumentException("Unknown ViewModel: " + modelClass);
    }
}
