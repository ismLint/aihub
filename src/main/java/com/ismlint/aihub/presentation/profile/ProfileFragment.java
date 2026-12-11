package com.ismlint.aihub.presentation.profile;

import android.os.Bundle;
import android.view.LayoutInflater;
import android.view.View;
import android.view.ViewGroup;
import androidx.annotation.NonNull;
import androidx.annotation.Nullable;
import androidx.fragment.app.Fragment;
import androidx.lifecycle.ViewModelProvider;
import androidx.navigation.Navigation;
import com.ismlint.aihub.AIHubApplication;
import com.ismlint.aihub.R;
import com.ismlint.aihub.databinding.FragmentProfileBinding;

public final class ProfileFragment extends Fragment {
    private FragmentProfileBinding binding;
    private ProfileViewModel viewModel;
    @Nullable @Override public View onCreateView(@NonNull LayoutInflater inflater, @Nullable ViewGroup container, @Nullable Bundle state) {
        binding = FragmentProfileBinding.inflate(inflater, container, false); return binding.getRoot();
    }
    @Override public void onViewCreated(@NonNull View view, @Nullable Bundle state) {
        AIHubApplication app = (AIHubApplication) requireActivity().getApplication();
        viewModel = new ViewModelProvider(this, new ProfileViewModelFactory(app.getAppContainer().sessionRepository)).get(ProfileViewModel.class);
        binding.username.setText(viewModel.getUsername()); binding.email.setText(viewModel.getEmail());
        binding.backButton.setOnClickListener(v -> Navigation.findNavController(v).navigateUp());
        binding.settingsButton.setOnClickListener(v -> Navigation.findNavController(v).navigate(R.id.action_profile_to_settings));
        binding.logoutButton.setOnClickListener(v -> logout());
    }
    private void logout() {
        viewModel.logout();
        Navigation.findNavController(binding.getRoot()).popBackStack(R.id.authorizationFragment, false);
    }
    @Override public void onDestroyView() { super.onDestroyView(); binding = null; }
}
