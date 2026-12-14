package com.ismlint.aihub.presentation.history;

import android.os.Bundle;
import android.view.Gravity;
import android.view.LayoutInflater;
import android.view.View;
import android.view.ViewGroup;
import android.widget.LinearLayout;
import android.widget.TextView;

import androidx.annotation.NonNull;
import androidx.annotation.Nullable;
import androidx.core.content.ContextCompat;
import androidx.fragment.app.Fragment;
import androidx.lifecycle.ViewModelProvider;
import androidx.navigation.Navigation;

import com.ismlint.aihub.AIHubApplication;
import com.ismlint.aihub.R;
import com.ismlint.aihub.data.chat.ChatMessage;
import com.ismlint.aihub.databinding.FragmentHistoryBinding;

import java.util.List;

public final class HistoryFragment extends Fragment {
    private FragmentHistoryBinding binding;

    @Nullable @Override public View onCreateView(@NonNull LayoutInflater inflater, @Nullable ViewGroup container, @Nullable Bundle state) {
        binding = FragmentHistoryBinding.inflate(inflater, container, false);
        return binding.getRoot();
    }

    @Override public void onViewCreated(@NonNull View view, @Nullable Bundle state) {
        AIHubApplication app = (AIHubApplication) requireActivity().getApplication();
        HistoryViewModel model = new ViewModelProvider(this, new HistoryViewModelFactory(
                app.getAppContainer().chatRepository)).get(HistoryViewModel.class);
        binding.backButton.setOnClickListener(v -> Navigation.findNavController(v).navigateUp());
        model.getMessages().observe(getViewLifecycleOwner(), this::renderMessages);
    }

    private void renderMessages(@NonNull List<ChatMessage> messages) {
        binding.historyContainer.removeViews(1, Math.max(0, binding.historyContainer.getChildCount() - 1));
        if (messages.isEmpty()) {
            TextView empty = new TextView(requireContext());
            empty.setText(R.string.history_empty);
            empty.setTextColor(ContextCompat.getColor(requireContext(), R.color.auth_label));
            empty.setTextSize(15);
            empty.setGravity(Gravity.CENTER);
            binding.historyContainer.addView(empty, new LinearLayout.LayoutParams(-1, 0, 1));
            return;
        }
        for (int i = 0; i < messages.size(); i += 2) {
            ChatMessage userMessage = messages.get(i);
            TextView item = new TextView(requireContext());
            item.setText(userMessage.getText());
            item.setTextColor(ContextCompat.getColor(requireContext(), R.color.auth_text));
            item.setTextSize(15);
            item.setPadding(16, 16, 16, 16);
            item.setBackgroundResource(R.drawable.bg_card);
            LinearLayout.LayoutParams params = new LinearLayout.LayoutParams(-1, -2);
            params.setMargins(0, 12, 0, 0);
            binding.historyContainer.addView(item, params);
        }
    }

    @Override public void onDestroyView() { super.onDestroyView(); binding = null; }
}
