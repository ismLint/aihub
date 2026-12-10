package com.ismlint.aihub.presentation.home;

import androidx.annotation.NonNull;
import androidx.lifecycle.LiveData;
import androidx.lifecycle.MutableLiveData;
import androidx.lifecycle.ViewModel;

import com.ismlint.aihub.data.chat.ChatMessage;
import com.ismlint.aihub.data.chat.ChatRepository;

import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

public final class HomeViewModel extends ViewModel {
    private final ChatRepository repository;
    private final MutableLiveData<List<ChatMessage>> messages =
            new MutableLiveData<>(new ArrayList<>());
    private final MutableLiveData<String> selectedModel = new MutableLiveData<>("OpenAI");

    public HomeViewModel(@NonNull ChatRepository repository) { this.repository = repository; }

    public LiveData<List<ChatMessage>> getMessages() { return messages; }
    public LiveData<String> getSelectedModel() { return selectedModel; }

    public void selectModel(@NonNull String model) { selectedModel.setValue(model); }

    public void sendMessage(@NonNull String text) {
        String cleanText = text.trim();
        if (cleanText.isEmpty()) return;
        List<ChatMessage> updated = new ArrayList<>(currentMessages());
        updated.add(new ChatMessage(cleanText, true));
        updated.add(new ChatMessage(repository.getMockReply(cleanText, currentModel()), false));
        messages.setValue(updated);
    }

    @NonNull private List<ChatMessage> currentMessages() {
        List<ChatMessage> value = messages.getValue();
        return value == null ? Collections.emptyList() : value;
    }

    @NonNull private String currentModel() {
        String value = selectedModel.getValue();
        return value == null ? "OpenAI" : value;
    }
}
