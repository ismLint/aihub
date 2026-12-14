package com.ismlint.aihub.presentation.providers;

import android.graphics.drawable.GradientDrawable;
import android.os.Bundle;
import android.view.Gravity;
import android.view.LayoutInflater;
import android.view.View;
import android.view.ViewGroup;
import android.widget.Button;
import android.widget.LinearLayout;
import android.widget.TextView;
import androidx.annotation.NonNull;
import androidx.annotation.Nullable;
import androidx.core.content.ContextCompat;
import androidx.fragment.app.Fragment;
import androidx.lifecycle.ViewModelProvider;
import androidx.navigation.Navigation;
import com.google.android.material.snackbar.Snackbar;
import com.ismlint.aihub.AIHubApplication;
import com.ismlint.aihub.R;
import com.ismlint.aihub.data.provider.AIProvider;
import com.ismlint.aihub.databinding.FragmentProvidersBinding;
import java.util.List;

public final class ProvidersFragment extends Fragment {
    private FragmentProvidersBinding binding;
    private ProvidersViewModel viewModel;
    @Nullable @Override public View onCreateView(@NonNull LayoutInflater inflater, @Nullable ViewGroup container, @Nullable Bundle state) { binding = FragmentProvidersBinding.inflate(inflater, container, false); return binding.getRoot(); }
    @Override public void onViewCreated(@NonNull View view, @Nullable Bundle state) {
        AIHubApplication app = (AIHubApplication) requireActivity().getApplication();
        viewModel = new ViewModelProvider(this, new ProvidersViewModelFactory(app.getAppContainer().providerRepository)).get(ProvidersViewModel.class);
        binding.backButton.setOnClickListener(v -> Navigation.findNavController(v).navigateUp());
        viewModel.getProviders().observe(getViewLifecycleOwner(), this::renderProviders);
    }
    private void renderProviders(@NonNull List<AIProvider> providers) {
        for (int i = binding.providersContainer.getChildCount() - 1; i >= 2; i--) binding.providersContainer.removeViewAt(i);
        for (AIProvider provider : providers) {
            LinearLayout card = new LinearLayout(requireContext()); card.setOrientation(LinearLayout.HORIZONTAL); card.setGravity(Gravity.CENTER_VERTICAL); card.setPadding(16, 12, 12, 12); card.setBackgroundResource(R.drawable.bg_card);
            LinearLayout.LayoutParams cp = new LinearLayout.LayoutParams(-1, ViewGroup.LayoutParams.WRAP_CONTENT); cp.setMargins(0, 12, 0, 0); binding.providersContainer.addView(card, cp);
            TextView mark = new TextView(requireContext()); mark.setText(provider.getIdentifier()); mark.setGravity(Gravity.CENTER); mark.setTextColor(ContextCompat.getColor(requireContext(), R.color.auth_button_text)); mark.setTextSize(18); GradientDrawable circle = new GradientDrawable(); circle.setColor(ContextCompat.getColor(requireContext(), R.color.auth_lavender)); circle.setShape(GradientDrawable.OVAL); mark.setBackground(circle); card.addView(mark, new LinearLayout.LayoutParams(48, 48));
            LinearLayout copy = new LinearLayout(requireContext()); copy.setOrientation(LinearLayout.VERTICAL); copy.setPadding(14, 0, 8, 0); LinearLayout.LayoutParams textParams = new LinearLayout.LayoutParams(0, -2, 1); card.addView(copy, textParams);
            TextView name = new TextView(requireContext()); name.setText(provider.getName()); name.setTextColor(ContextCompat.getColor(requireContext(), R.color.auth_text)); name.setTextSize(16); copy.addView(name);
            TextView status = new TextView(requireContext()); status.setText(provider.isConnected() ? R.string.provider_connected : R.string.provider_not_connected); status.setTextColor(ContextCompat.getColor(requireContext(), R.color.auth_label)); status.setTextSize(12); copy.addView(status);
            TextView description = new TextView(requireContext()); description.setText(provider.getDescription()); description.setTextColor(ContextCompat.getColor(requireContext(), R.color.auth_label)); description.setTextSize(12); copy.addView(description);
            LinearLayout actions = new LinearLayout(requireContext()); actions.setOrientation(LinearLayout.VERTICAL);
            Button add = new Button(requireContext()); add.setText(R.string.provider_add); add.setTextSize(10); add.setAllCaps(false); add.setOnClickListener(v -> { viewModel.addDemoConnection(provider.getName()); Snackbar.make(binding.getRoot(), R.string.provider_connected, Snackbar.LENGTH_SHORT).show(); }); actions.addView(add, new LinearLayout.LayoutParams(120, 48));
            Button view = new Button(requireContext()); view.setText(R.string.provider_view); view.setTextSize(10); view.setAllCaps(false); view.setOnClickListener(v -> showConnections(provider.getName())); actions.addView(view, new LinearLayout.LayoutParams(120, 48));
            card.addView(actions, new LinearLayout.LayoutParams(120, ViewGroup.LayoutParams.WRAP_CONTENT));
        }
    }

    private void showConnections(@NonNull String providerName) {
        java.util.List<String> connections = viewModel.getConnections(providerName);
        String message = connections.isEmpty() ? getString(R.string.provider_no_connections) : android.text.TextUtils.join("\n", connections);
        new androidx.appcompat.app.AlertDialog.Builder(requireContext()).setTitle(providerName).setMessage(message).setPositiveButton(android.R.string.ok, null).show();
    }
    @Override public void onDestroyView() { super.onDestroyView(); binding = null; }
}
