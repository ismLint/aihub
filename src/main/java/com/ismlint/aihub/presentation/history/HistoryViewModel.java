package com.ismlint.aihub.presentation.history;

import androidx.annotation.NonNull;
import androidx.lifecycle.LiveData;
import androidx.lifecycle.MutableLiveData;
import androidx.lifecycle.ViewModel;

import com.ismlint.aihub.data.chat.ChatMessage;
import com.ismlint.aihub.data.chat.ChatRepository;

import java.util.ArrayList;
import java.util.List;

public final class HistoryViewModel extends ViewModel {
    private final ChatRepository repository;
    private final MutableLiveData<List<ChatMessage>> messages;

    public HistoryViewModel(@NonNull ChatRepository repository) {
        this.repository = repository;
        messages = new MutableLiveData<>(new ArrayList<>(repository.getMessages()));
    }

    public LiveData<List<ChatMessage>> getMessages() { return messages; }
}
