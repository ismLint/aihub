package com.ismlint.aihub.data.provider;

import androidx.annotation.NonNull;

public final class AIProvider {
    private final String name;
    private final String identifier;
    private final String description;
    private final boolean connected;

    public AIProvider(@NonNull String name, @NonNull String identifier, @NonNull String description, boolean connected) {
        this.name = name;
        this.identifier = identifier;
        this.description = description;
        this.connected = connected;
    }
    @NonNull public String getName() { return name; }
    @NonNull public String getIdentifier() { return identifier; }
    @NonNull public String getDescription() { return description; }
    public boolean isConnected() { return connected; }
}
