package com.ismlint.aihub.presentation.history;

import androidx.annotation.NonNull;
import androidx.lifecycle.ViewModel;
import androidx.lifecycle.ViewModelProvider;

import com.ismlint.aihub.data.chat.ChatRepository;

public final class HistoryViewModelFactory implements ViewModelProvider.Factory {
    private final ChatRepository repository;
    public HistoryViewModelFactory(@NonNull ChatRepository repository) { this.repository = repository; }
    @NonNull @Override @SuppressWarnings("unchecked")
    public <T extends ViewModel> T create(@NonNull Class<T> modelClass) {
        if (modelClass.isAssignableFrom(HistoryViewModel.class)) return (T) new HistoryViewModel(repository);
        throw new IllegalArgumentException("Unknown ViewModel: " + modelClass);
    }
}
