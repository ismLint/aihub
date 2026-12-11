package com.ismlint.aihub.data.provider;

import androidx.annotation.NonNull;
import java.util.Arrays;
import java.util.List;

public final class LocalProviderRepository implements ProviderRepository {
    @NonNull @Override public List<AIProvider> getProviders() {
        return Arrays.asList(
                new AIProvider("OpenAI", "O", "GPT models for general-purpose chat", false),
                new AIProvider("Gemini", "G", "Google multimodal AI models", false),
                new AIProvider("Claude", "C", "Anthropic assistant models", false),
                new AIProvider("DeepSeek", "D", "Reasoning and coding models", false));
    }
}
