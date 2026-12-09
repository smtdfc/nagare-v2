import { get } from "@/lib/axios";
import {
  GetModelsEndpoint,
  GetModelsResponse,
  ListModelProvidersEndpoint,
  ListModelProvidersResponse,
  ModelProvider,
} from "@nagare-app/dtos";

export class ModelProviderService {
  static async listModelProviders() {
    try {
      const resp = await get<ListModelProvidersResponse>(
        ListModelProvidersEndpoint,
      );

      return resp.data.model_providers as ModelProvider[];
    } catch (err) {
      throw err;
    }
  }

  static async getModels(provider: string) {
    try {
      const resp = await get<GetModelsResponse>(
        GetModelsEndpoint.replace(":id", provider),
      );

      return resp.data.models;
    } catch (err) {
      throw err;
    }
  }
}
