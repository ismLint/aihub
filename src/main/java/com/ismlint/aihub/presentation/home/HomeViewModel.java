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
    private final MutableLiveData<List<ChatMessage>> messages = new MutableLiveData<>();
    private final MutableLiveData<String> selectedModel = new MutableLiveData<>("OpenAI");

    public HomeViewModel(@NonNull ChatRepository repository) {
        this.repository = repository;
        messages.setValue(new ArrayList<>(repository.getMessages()));
    }

    public LiveData<List<ChatMessage>> getMessages() { return messages; }
    public LiveData<String> getSelectedModel() { return selectedModel; }

    public void selectModel(@NonNull String model) { selectedModel.setValue(model); }

    public void sendMessage(@NonNull String text) {
        String cleanText = text.trim();
        if (cleanText.isEmpty()) return;
        ChatMessage userMessage = new ChatMessage(cleanText, true);
        ChatMessage assistantMessage = new ChatMessage(repository.getMockReply(cleanText, currentModel()), false);
        repository.addMessages(userMessage, assistantMessage);
        messages.setValue(new ArrayList<>(repository.getMessages()));
    }

    public void startNewChat() { repository.clearMessages(); messages.setValue(new ArrayList<>()); }

    @NonNull private List<ChatMessage> currentMessages() {
        List<ChatMessage> value = messages.getValue();
        return value == null ? Collections.emptyList() : value;
    }

    @NonNull private String currentModel() {
        String value = selectedModel.getValue();
        return value == null ? "OpenAI" : value;
    }
}
