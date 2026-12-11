package com.ismlint.aihub.data.provider;

import androidx.annotation.NonNull;
import java.util.List;

public interface ProviderRepository {
    @NonNull List<AIProvider> getProviders();
}
