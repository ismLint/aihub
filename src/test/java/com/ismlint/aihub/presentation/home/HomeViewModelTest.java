package com.ismlint.aihub.presentation.home;

import com.ismlint.aihub.data.chat.ChatRepository;
import androidx.arch.core.executor.testing.InstantTaskExecutorRule;

import org.junit.Test;
import org.junit.Rule;

import static org.junit.Assert.assertEquals;

import com.ismlint.aihub.data.chat.ChatMessage;
import java.util.ArrayList;
import java.util.List;

public final class HomeViewModelTest {
    @Rule public final InstantTaskExecutorRule instantTaskExecutorRule = new InstantTaskExecutorRule();
    @Test
    public void sendMessageAddsUserAndMockAiMessages() {
        HomeViewModel viewModel = new HomeViewModel(new FakeRepository());

        viewModel.sendMessage("Hello");

        assertEquals(2, viewModel.getMessages().getValue().size());
        assertEquals("Hello", viewModel.getMessages().getValue().get(0).getText());
        assertEquals("mock for OpenAI", viewModel.getMessages().getValue().get(1).getText());
    }

    @Test
    public void selectedModelIsUsedByMockRepository() {
        ChatRepository repository = new FakeRepository() {
            @Override public String getMockReply(String prompt, String model) { return model; }
        };
        HomeViewModel viewModel = new HomeViewModel(repository);

        viewModel.selectModel("Claude");
        viewModel.sendMessage("Hi");

        assertEquals("Claude", viewModel.getSelectedModel().getValue());
        assertEquals("Claude", viewModel.getMessages().getValue().get(1).getText());
    }

    private static class FakeRepository implements ChatRepository {
        private final List<ChatMessage> messages = new ArrayList<>();
        @Override public String getMockReply(String prompt, String model) { return "mock for " + model; }
        @Override public void addMessages(ChatMessage user, ChatMessage assistant) { messages.add(user); messages.add(assistant); }
        @Override public List<ChatMessage> getMessages() { return new ArrayList<>(messages); }
    }
}
