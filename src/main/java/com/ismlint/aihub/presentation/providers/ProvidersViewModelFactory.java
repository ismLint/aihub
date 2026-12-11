package com.ismlint.aihub.presentation.providers;

import androidx.annotation.NonNull;
import androidx.lifecycle.ViewModel;
import androidx.lifecycle.ViewModelProvider;
import com.ismlint.aihub.data.provider.ProviderRepository;

public final class ProvidersViewModelFactory implements ViewModelProvider.Factory {
    private final ProviderRepository repository;
    public ProvidersViewModelFactory(@NonNull ProviderRepository repository) { this.repository = repository; }
    @NonNull @Override @SuppressWarnings("unchecked")
    public <T extends ViewModel> T create(@NonNull Class<T> modelClass) {
        if (modelClass.isAssignableFrom(ProvidersViewModel.class)) return (T) new ProvidersViewModel(repository);
        throw new IllegalArgumentException("Unknown ViewModel: " + modelClass);
    }
}
