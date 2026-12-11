package com.ismlint.aihub.presentation.providers;

import androidx.annotation.NonNull;
import androidx.lifecycle.LiveData;
import androidx.lifecycle.MutableLiveData;
import androidx.lifecycle.ViewModel;
import com.ismlint.aihub.data.provider.AIProvider;
import com.ismlint.aihub.data.provider.ProviderRepository;
import java.util.List;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.Map;

public final class ProvidersViewModel extends ViewModel {
    private final MutableLiveData<List<AIProvider>> providers;
    private final Map<String, List<String>> connections = new HashMap<>();
    public ProvidersViewModel(@NonNull ProviderRepository repository) {
        providers = new MutableLiveData<>(repository.getProviders());
    }
    public LiveData<List<AIProvider>> getProviders() { return providers; }

    public void addDemoConnection(@NonNull String providerName) {
        List<AIProvider> updated = new ArrayList<>();
        List<AIProvider> current = providers.getValue();
        if (current == null) return;
        List<String> providerConnections = connections.get(providerName);
        if (providerConnections == null) {
            providerConnections = new ArrayList<>();
            connections.put(providerName, providerConnections);
        }
        providerConnections.add("Demo connection " + (providerConnections.size() + 1));
        for (AIProvider provider : current) {
            updated.add(provider.getName().equals(providerName)
                    ? new AIProvider(provider.getName(), provider.getIdentifier(), provider.getDescription(), true)
                    : provider);
        }
        providers.setValue(updated);
    }

    public int getConnectionCount(@NonNull String providerName) {
        List<String> providerConnections = connections.get(providerName);
        return providerConnections == null ? 0 : providerConnections.size();
    }

    @NonNull public List<String> getConnections(@NonNull String providerName) {
        List<String> providerConnections = connections.get(providerName);
        return providerConnections == null ? new ArrayList<>() : new ArrayList<>(providerConnections);
    }
}
